# 0003. Leer el contenido de las páginas

- **Estado:** Accepted (2027-01-01)

## Contexto

`ddg-cli` devolvía solo título, URL y descripción, y el alcance excluía el contenido de las páginas.
Agentes y usuarios necesitan leerlo sin montar herramientas aparte.

## Decisión

1. `ddg-cli` puede obtener el contenido de los resultados (`-content`) y de una URL (`read`).
2. La descarga y la extracción van dentro del binario. Sin IA ni API keys: no redacta resúmenes.
3. Los navegadores son programas externos opcionales. No se empaquetan.
4. Se mantiene que `ddg-cli` no resuelve captchas. `camoufox-cli` solo se usa si se pide.

## Consecuencias

- Cambia el alcance descrito en `context.md`.
- Entran dependencias nuevas y el binario crece (la prueba pesó 16 MB, contra 7 MB actuales).
- Sin las opciones nuevas, el comportamiento no cambia.

## Alternativas

- **Dejar `ddg-cli` solo como buscador** y combinar herramientas: exige que cada usuario las instale.
- **Herramienta nueva aparte:** duplica el buscador.
- **Adoptar RustXNG:** se prueba por separado; no reemplaza este proyecto.
