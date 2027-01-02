# Diferencias del fork

Frente a [kr4phy/ddg-cli](https://github.com/kr4phy/ddg-cli). El porqué está en
[ADR 0001](adr/0001-fork-bioodev.md) y [ADR 0002](adr/0002-estructura-y-mantenimiento-propio.md).

| Área | Original | Este fork |
| --- | --- | --- |
| Paginación | `-limit` mayor a 10 devolvía 10 en silencio | recorre páginas reales |
| HTTP | sin timeout | `-timeout`, 15 s por defecto |
| Claves JSON | `Index`, `Title`, `URL` | `index`, `title`, `url` |
| Página de challenge | se reportaba como `No results found.` | error claro, exit `3` |
| Salida | texto, mínimo, JSON | además URLs, markdown y color |
| Filtros | ninguno | dominio, regex y fecha |
| Posición de flags | solo antes de la consulta | en cualquier posición |
| Lectura de páginas | ninguna | `read`, `-content`, `-find`, con `robots.txt` (RFC 9309) y sin IA |
| Pruebas y CI | ninguna | pruebas offline, CI con `go vet`, `gofmt`, detector de carreras y escaneo OSV |
| Releases | se detuvieron en v0.2.3 | 6 plataformas por tag, con `SHA256SUMS` y notas desde el changelog |
| Uso con agentes | ninguno | incluye una skill (`skills/ddg-cli/SKILL.md`) |
