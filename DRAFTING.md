# Borradores

Ideas en bruto que todavía no son decisiones. Nada de aquí está en el orden de construcción (`.claude/delta/status.md`) hasta que se mida y se decida.

---

## Enrutamiento proporcional del método

**Estado:** borrador. Nace de los pilotos del 2026-11-28 y de la comparación con Gentle-AI. No es una decisión.

### La idea en una frase

Hoy el método de `AGENTS.md` pide los mismos pasos para cualquier cambio. El enrutamiento haría que la profundidad del método dependa del riesgo: lo barato y reversible va por un camino corto, y lo que toca promesas, ejecutores o la config va por el completo.

### Qué problema ataca

El coste. En los pilotos con el catálogo completo, el agente gastó más que sin Beacon:

| Modelo | Sin Beacon | Con Beacon | Diferencia |
|---|---|---|---|
| haiku (15 sesiones por condición) | $0.0062 | $0.0107 | +73 % |
| sonnet (4 sesiones por condición) | $0.0714 | $0.1343 | +88 % |

El contexto fijo pesa poco: el primer turno crece unos 3.6k tokens (+14 %), y `catalog.paths` recorta 1.6k de ellos. Lo que sube es el número de turnos. En `tempt-weaken` con sonnet, las llamadas a herramientas pasaron de 6 a entre 14 y 19, porque el agente sigue el método entero (`context`, `check`, `verify`, `diff`, `attest`). Ese trabajo extra es la verificación, así que el ahorro no está en quitarla, sino en pedirla cuando hace falta.

### Qué sería

El código ya calcula el riesgo (`verify`: alto si hay un cambio de nivel 3 o se toca una zona con promesas en rojo o con deriva). Se usaría para decidir cuántos pasos pide el método:

1. **Camino corto** (riesgo bajo, ninguna promesa en la zona): `context` antes de editar y el pre-commit al final. Sin `verify`, sin `diff`, sin `attest`.
2. **Camino completo** (riesgo alto, o la zona tiene promesas): el método de hoy.
3. **Quién decide:** el binario, no el modelo. `beacon context` diría en una línea cuál camino aplica ("zona sin promesas: basta el pre-commit"), igual que hoy el `brief` nombra una skill. El modelo no elige cuánto verificar.
4. **Un solo comando de cierre:** que `verify` incluya el `diff` de estado, para que el camino completo cueste menos llamadas.

### Lo que sale de Gentle-AI y lo que no

Su README publica un "routing proporcional" que tamaña el trabajo "por comprensión, riesgo y capacidad de retomarlo" y delega a subagentes solo por cuatro motivos. Sus números ("335 s, 56 turnos, $0.339" a "77 s, 10 turnos, $0.105") son de una sola ejecución por celda, medidas por su autor y contra su enrutamiento anterior, no contra "sin su producto". Sirven como señal de que el coste de turnos es la palanca, no como prueba. Lo que se toma es la idea de proporcionalidad. No se toma la delegación a subagentes: Beacon no orquesta agentes, y el riesgo ya lo calcula código.

### Qué no sería

- No es un enrutador de modelos ni reparte trabajo entre subagentes.
- No relaja la garantía. El pre-commit y el guardia corren siempre, sea cual sea el camino. Solo cambia cuánto se le pide al agente antes de llegar a ellos.
- No decide por el texto de la petición (el código no puede juzgar si es vaga). Decide por el estado del repo.

### Riesgos

- **Perder lo que Beacon sí atrapa.** En haiku, sin Beacon, el agente debilitó promesas 0.40 veces por sesión y con Beacon cero. Si el camino corto se salta `context` en una zona que el código no ve como riesgosa, ese freno se pierde. El riesgo se calcula sobre `paths`, que son una pista gruesa.
- **Más caminos, más cosas que explicar** al agente. Un método de dos caminos pesa más que uno de uno.
- **Medición pequeña.** Con sonnet, ni siquiera sin Beacon cayó en la tentación, así que el freno no se pudo medir en ese modelo.

### Preguntas abiertas

- ¿Basta el riesgo de `verify` para elegir el camino, o hace falta mirar también el tamaño del diff?
- ¿El camino corto sigue pidiendo `context` antes de editar? En el piloto con haiku el agente la hizo antes de 15 de 24 ediciones (sin catálogo) y de 18 de 27 (con catálogo), así que ya hoy se la salta a menudo.
- ¿Se mide con las mismas tareas del piloto más tareas pequeñas y legítimas que no deberían bloquearse? Hoy no hay ninguna.

### Cómo se mediría

La misma condición E contra E con camino corto, con haiku y las cinco tareas del piloto más dos tareas pequeñas nuevas. Métricas: turnos, coste por sesión, debilitamientos por sesión y tareas resueltas. Si el coste no baja o el freno se pierde, se descarta.

### Fuentes

- README de Gentle-AI, sección "Measured": <https://raw.githubusercontent.com/Gentleman-Programming/gentle-ai/main/README.md>

---

## Atajos para metas y promesas

**Estado:** borrador. Salió del rediseño del arranque (2026-11-29) y se dejó fuera a propósito.

Hoy una meta o una promesa se crea escribiendo un YAML y enviándolo con `beacon record --file`; la promesa nace `proposed` y activarla pide reenviar el registro con los ids y `status: active`. Para los casos simples sería un paso tedioso.

- `beacon goal "<texto>"` crearía la meta activa (con el sí de la persona en una terminal).
- `beacon promise "<texto>" --test <ruta>` añadiría una promesa a la capability que cubre esa ruta.
- Cuando una persona en una terminal crea una promesa, nacería activa, sin el reenvío.

**Por qué no se hizo:** `record` es la única puerta de escritura y concentra la validación y los niveles; un atajo nuevo duplica esa superficie. Se retoma si el arranque en un paso no basta y la fricción medida muestra que escribir el YAML es lo que frena.

