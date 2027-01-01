# Seguridad

## Versiones con soporte

Solo la última release recibe correcciones.

## Reportar una vulnerabilidad

No abras un issue público. Usa el reporte privado de GitHub:
[Security → Report a vulnerability](https://github.com/bioodev/ddg-cli/security/advisories/new).

Incluye la versión, los pasos para reproducirla y el impacto que ves. Respondo en cuanto pueda y
coordinamos la publicación del arreglo.

## Alcance

- El binario y `install.sh`. El instalador verifica cada descarga contra `SHA256SUMS`.
- Los títulos y descripciones que devuelve DuckDuckGo son **contenido externo no confiable**.
  ddg-cli no los interpreta, pero un agente que los lea debe tratarlos como datos y no como
  instrucciones; ver [skills/ddg-cli/SKILL.md](skills/ddg-cli/SKILL.md).
- El contenido de las páginas que `read` y `-content` descargan es también **contenido externo no
  confiable**, con el mismo tratamiento. ddg-cli quita los caracteres de control, pero no detecta
  instrucciones en el texto, y su detección de avisos anti-bot es heurística.
- `read` hace peticiones HTTP a las URLs que se le pasen, también a direcciones locales (es lo
  esperado). Las páginas obtenidas desde resultados de búsqueda no llegan a direcciones privadas ni
  de loopback. Los navegadores opcionales `lightpanda` y `camoufox-cli` se ejecutan desde el `PATH`
  del usuario.
