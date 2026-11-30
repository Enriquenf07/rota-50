package clientes

import (
	"fmt"
	"html"

	"rota-50/backend/internal/email"
)

// emailLinkAcesso monta o e-mail com o link mágico, na identidade da marca.
// HTML com estilos inline e tabelas: é o que funciona em Gmail, Outlook e celulares.
func emailLinkAcesso(para, link string) email.Mensagem {
	minutos := int(LinkDuracao.Minutes())
	l := html.EscapeString(link)

	corpo := fmt.Sprintf(`<!doctype html>
<html lang="pt-BR">
<body style="margin:0;padding:0;background:#F4F1EA;">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background:#F4F1EA;padding:40px 16px;">
<tr><td align="center">
  <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:520px;background:#FFFFFF;border-radius:6px;overflow:hidden;">
    <tr><td style="background:#0B2545;padding:28px 36px;">
      <span style="font-family:Georgia,'Times New Roman',serif;font-size:26px;color:#F4F1EA;">Rota <span style="color:#D4AF37;">50</span></span><br>
      <span style="font-family:Arial,sans-serif;font-size:10px;letter-spacing:4px;color:#F4F1EA;">TRAVEL</span>
    </td></tr>
    <tr><td style="padding:36px;font-family:Arial,Helvetica,sans-serif;color:#1C1C1C;font-size:17px;line-height:1.6;">
      <h1 style="margin:0 0 16px;font-family:Georgia,'Times New Roman',serif;font-weight:normal;font-size:28px;color:#0B2545;">Seu acesso à Rota 50</h1>
      <p style="margin:0 0 28px;">Clique no botão abaixo para entrar na sua conta. Não é preciso senha.</p>
      <table role="presentation" cellpadding="0" cellspacing="0"><tr><td style="border-radius:4px;background:#0B2545;">
        <a href="%[1]s" style="display:inline-block;padding:16px 32px;font-family:Arial,sans-serif;font-size:17px;font-weight:bold;color:#F4F1EA;text-decoration:none;">Entrar na minha conta</a>
      </td></tr></table>
      <p style="margin:28px 0 0;font-size:15px;color:#4A4F57;">O link vale por %[2]d minutos e só pode ser usado uma vez.</p>
      <p style="margin:16px 0 0;font-size:15px;color:#4A4F57;">Se o botão não funcionar, copie e cole este endereço no navegador:<br>
        <a href="%[1]s" style="color:#2C6570;word-break:break-all;">%[1]s</a></p>
      <p style="margin:28px 0 0;padding-top:20px;border-top:1px solid #E8E2D4;font-size:14px;color:#4A4F57;">Não pediu este acesso? Pode ignorar este e-mail com tranquilidade: ninguém entra na sua conta sem clicar no link.</p>
    </td></tr>
  </table>
</td></tr>
</table>
</body>
</html>`, l, minutos)

	texto := fmt.Sprintf(`Seu acesso à Rota 50 Travel

Abra o link abaixo para entrar na sua conta (não é preciso senha):

%s

O link vale por %d minutos e só pode ser usado uma vez.

Não pediu este acesso? Pode ignorar este e-mail: ninguém entra na sua conta sem clicar no link.`, link, minutos)

	return email.Mensagem{
		Para:    para,
		Assunto: "Seu link de acesso — Rota 50 Travel",
		HTML:    corpo,
		Texto:   texto,
	}
}
