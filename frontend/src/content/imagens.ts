// Fotos provisórias do Unsplash (licença livre para uso comercial).
// Substitua por fotos próprias da Rota 50 quando houver.

function unsplash(id: string, largura: number) {
  return `https://images.unsplash.com/${id}?auto=format&fit=crop&q=75&w=${largura}`
}

function srcSet(id: string, larguras: number[]) {
  return larguras.map((w) => `${unsplash(id, w)} ${w}w`).join(', ')
}

const HERO = 'photo-1493976040374-85c8e12f0c0e'
const FILOSOFIA = 'photo-1476514525535-07fb3b4ae5f1'

export const imagens = {
  hero: {
    src: unsplash(HERO, 1920),
    srcSet: srcSet(HERO, [800, 1280, 1920, 2560]),
    alt: 'Rua histórica de Kyoto ao entardecer, com o pagode Yasaka ao fundo',
  },
  filosofia: {
    src: unsplash(FILOSOFIA, 1200),
    srcSet: srcSet(FILOSOFIA, [600, 900, 1200, 1600]),
    alt: 'Proa de um barco de madeira sobre um lago verde-esmeralda, cercado por montanhas',
  },
}
