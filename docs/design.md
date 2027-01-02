---
version: alpha
name: ddg-cli
description: Herramienta de terminal, sobria como una página de manual impresa.
colors:
  primary: "#272629"
  secondary: "#381C18"
  tertiary: "#C8253D"
  neutral: "#F7F4EE"
  tertiary-on-dark: "#F0697C"
  muted: "#5E5557"
  line: "#8C8377"
typography:
  headline:
    fontFamily: IBM Plex Mono
    fontSize: 32px
    fontWeight: 600
    lineHeight: 1.2
  body:
    fontFamily: IBM Plex Sans
    fontSize: 16px
    fontWeight: 400
    lineHeight: 1.5
  code:
    fontFamily: IBM Plex Mono
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.5
rounded:
  sm: 4px
spacing:
  sm: 8px
  md: 16px
  lg: 32px
components:
  caption:
    backgroundColor: "{colors.neutral}"
    textColor: "{colors.muted}"
    typography: "{typography.body}"
  divider:
    backgroundColor: "{colors.line}"
  page:
    backgroundColor: "{colors.neutral}"
    textColor: "{colors.primary}"
    typography: "{typography.body}"
    padding: "{spacing.lg}"
  title:
    backgroundColor: "{colors.neutral}"
    textColor: "{colors.secondary}"
    typography: "{typography.headline}"
  accent:
    backgroundColor: "{colors.neutral}"
    textColor: "{colors.tertiary}"
    typography: "{typography.code}"
  code-block:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.neutral}"
    typography: "{typography.code}"
    rounded: "{rounded.sm}"
    padding: "{spacing.md}"
  accent-dark:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.tertiary-on-dark}"
    typography: "{typography.code}"
---

## Overview

Identidad de `ddg-cli`: **«Busca, filtra, lee. Sin abrir el navegador.»**

Habla primero a quien trabaja en terminal; los agentes de IA son el segundo uso. El tono es sobrio y
directo, de herramienta Unix: frases cortas, verbos y sin adjetivos.

Es un cliente independiente y no debe parecer oficial de DuckDuckGo: sin pato y sin naranja.

## Colors

- **primary (`#272629`)**: tinta. Texto y fondo en la versión oscura.
- **secondary (`#381C18`)**: tinta cálida para títulos. Casi no se distingue de la tinta, así que no
  sirve para diferenciar información.
- **tertiary (`#C8253D`)**: el único acento. Marca una cosa por vista.
- **neutral (`#F7F4EE`)**: papel, el mismo fondo de los diagramas.
- **tertiary-on-dark (`#F0697C`)**: el acento sobre fondo oscuro, donde `#C8253D` pierde contraste.

El rojo puede leerse como error: no lo uses en mensajes de estado ni como única señal.

## Typography

IBM Plex Mono para títulos y código, IBM Plex Sans para el texto. GitHub usa sus propias fuentes en
el README, así que aplica a diagramas y páginas propias. En el logo las letras son de IBM Plex Mono
SemiBold convertidas en trazos.

## Layout

Una columna, alineada a la izquierda. Espaciado en múltiplos de 8 px.

## Shapes

Trazos rectos de grosor constante. Radio de 4 px solo en bloques de código.

El logo es la «/» con que se busca en `less` y `vim`, más el cursor: [logo.svg](assets/logo.svg) sobre
fondo claro y [logo-dark.svg](assets/logo-dark.svg) sobre fondo oscuro.
En el README va [logo-card.svg](assets/logo-card.svg), con fondo propio: GitHub puede mostrar un tema
distinto al del sistema.

## Do's and Don'ts

- Muestra comandos y salida reales.
- No uses pato, naranja ni nada que sugiera relación oficial con DuckDuckGo.
- No prometas más de lo que hace: filtra y lee resultados de un buscador.

## Diagramas

Los tres diagramas Trama usan [tema-trama.json](tema-trama.json): estos colores (`muted` y `line` son
los grises de texto secundario y líneas), IBM Plex ([tema/fonts](tema/fonts), licencia OFL) y el logo.
[logo-mark.svg](assets/logo-mark.svg) es el símbolo solo, para la cabecera de arquitectura. Se
regeneran desde un repo de Trama con `--theme-file`:
`node cli/trama-render.mjs --trama <repo>/docs/<nombre>.trama --theme-file <repo>/docs/tema-trama.json`,
más `--view`, `--format` y `--style compacta` en los de flujo.
