// Package uploads gera URLs assinadas para o navegador enviar imagens direto
// ao Cloudflare R2 (API compatível com S3), sem o arquivo passar pela API.
//
// Fluxo: painel pede uma URL → backend valida tipo/tamanho e assina um PUT
// válido por poucos minutos → navegador envia o arquivo ao R2 → painel grava
// a URL pública da imagem na viagem.
package uploads

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"rota-50/backend/internal/handler"
)

const (
	TamanhoMaximo = 10 << 20 // 10 MB (o painel já reduz a foto antes de enviar)
	validade      = 5 * time.Minute
)

// tipos aceitos → extensão do arquivo
var tipos = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
	"image/avif": "avif",
}

type Config struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	// URL pública do bucket: domínio próprio (https://img.rota50.com.br) ou o r2.dev.
	PublicURL string
	// Endpoint S3. Vazio = https://<AccountID>.r2.cloudflarestorage.com (troque só para testes, ex.: MinIO).
	Endpoint string
}

func (c Config) Configurado() bool {
	return c.AccessKeyID != "" && c.SecretAccessKey != "" && c.Bucket != "" && c.PublicURL != "" &&
		(c.AccountID != "" || c.Endpoint != "")
}

type Assinatura struct {
	UploadURL string `json:"upload_url"`
	// cabeçalhos que o navegador precisa enviar no PUT (fazem parte da assinatura)
	Headers   map[string]string `json:"headers"`
	PublicURL string            `json:"public_url"`
	Chave     string            `json:"chave"`
}

// Assinador gera a URL de envio (interface para facilitar testes).
type Assinador interface {
	Assinar(ctx context.Context, chave, contentType string, tamanho int64) (string, map[string]string, error)
}

type R2 struct {
	presign *s3.PresignClient
	bucket  string
}

func NewR2(c Config) *R2 {
	endpoint := c.Endpoint
	if endpoint == "" {
		endpoint = fmt.Sprintf("https://%s.r2.cloudflarestorage.com", c.AccountID)
	}
	cli := s3.New(s3.Options{
		Region:       "auto", // o R2 usa "auto"
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(c.AccessKeyID, c.SecretAccessKey, ""),
		UsePathStyle: true,
	})
	return &R2{presign: s3.NewPresignClient(cli), bucket: c.Bucket}
}

// Assinar devolve uma URL de PUT que só aceita exatamente esse tipo e tamanho.
func (r *R2) Assinar(ctx context.Context, chave, contentType string, tamanho int64) (string, map[string]string, error) {
	req, err := r.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(r.bucket),
		Key:           aws.String(chave),
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(tamanho),
		CacheControl:  aws.String("public, max-age=31536000, immutable"),
	}, s3.WithPresignExpires(validade))
	if err != nil {
		return "", nil, err
	}
	// Host e Content-Length o próprio navegador define (e não deixa o JS mexer).
	headers := map[string]string{}
	for k, v := range req.SignedHeader {
		switch http.CanonicalHeaderKey(k) {
		case "Host", "Content-Length":
		default:
			headers[http.CanonicalHeaderKey(k)] = strings.Join(v, ",")
		}
	}
	return req.URL, headers, nil
}

type Handler struct {
	Assinador Assinador // nil = upload não configurado
	PublicURL string
	Agora     func() time.Time
}

func NewHandler(c Config) *Handler {
	h := &Handler{PublicURL: strings.TrimRight(c.PublicURL, "/"), Agora: time.Now}
	if c.Configurado() {
		h.Assinador = NewR2(c)
	}
	return h
}

func novoID() string {
	b := make([]byte, 12)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Status: GET /api/v1/admin/uploads — o painel usa para saber se mostra o botão de envio.
func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	handler.JSON(w, http.StatusOK, map[string]any{
		"habilitado":     h.Assinador != nil,
		"tamanho_maximo": TamanhoMaximo,
	})
}

// Assinar: POST /api/v1/admin/uploads {"content_type": "image/jpeg", "tamanho": 123456}
func (h *Handler) Assinar(w http.ResponseWriter, r *http.Request) {
	if h.Assinador == nil {
		handler.Error(w, http.StatusServiceUnavailable,
			"O envio de fotos ainda não foi configurado. Use o endereço (URL) da imagem.")
		return
	}

	var body struct {
		ContentType string `json:"content_type"`
		Tamanho     int64  `json:"tamanho"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		handler.Error(w, http.StatusBadRequest, "dados inválidos")
		return
	}
	ext, ok := tipos[body.ContentType]
	if !ok {
		handler.Error(w, http.StatusUnprocessableEntity, "Formato não aceito. Envie uma foto JPG, PNG, WebP ou AVIF.")
		return
	}
	if body.Tamanho <= 0 || body.Tamanho > TamanhoMaximo {
		handler.Error(w, http.StatusUnprocessableEntity,
			fmt.Sprintf("A foto deve ter no máximo %d MB.", TamanhoMaximo>>20))
		return
	}

	agora := h.Agora()
	chave := fmt.Sprintf("viagens/%04d/%02d/%s.%s", agora.Year(), agora.Month(), novoID(), ext)

	url, headers, err := h.Assinador.Assinar(r.Context(), chave, body.ContentType, body.Tamanho)
	if err != nil {
		slog.Error("assinando upload", "err", err)
		handler.Error(w, http.StatusInternalServerError, "Não foi possível preparar o envio. Tente novamente.")
		return
	}
	handler.JSON(w, http.StatusOK, Assinatura{
		UploadURL: url,
		Headers:   headers,
		PublicURL: h.PublicURL + "/" + chave,
		Chave:     chave,
	})
}
