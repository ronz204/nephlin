# Redirección: de Beacon a Neplin

**Estado:** redirección **decidida** por la persona dueña del proyecto el 2026-12-17, tras revisar toda la KB (`.claude/delta/`). Todavía no está aplicada al código ni a la KB. Cuando se aplique, cada decisión pasa a su archivo de la KB y este documento se retira, igual que se hizo con `PLANNING.md`.

Este documento hace tres cosas:

1. Deja explícita la **nueva visión**: Neplin como un *harness* de rumbo, guías y sensores.
2. Dice **qué se mantiene, qué se quita, qué se pospone y qué se extrae**.
3. Explica **la ingeniería detrás**: los conceptos, de dónde salieron y qué dolor atacan.

---

## 0. Decisiones tomadas (2026-12-17)

| Tema | Decisión |
|---|---|
| **Nombre** | Beacon pasa a llamarse **Neplin**: binario `neplin`, carpeta `.neplin/`, ids `np-a1b2`. Antes de publicar hay que revisar choques del nombre en GitHub, Homebrew y Scoop |
| **Commits y CI** | Snares sale entero: sin pre-commit, sin CI y sin guardia. Neplin **lee** git, no le instala nada |
| **Entrega** | **El agente puede hacer commits normales, pero nunca push.** Push y pull quedan con la persona |
| **Piezas extraíbles** | **Tres proyectos aparte** que no se conocen entre sí: `spider` (memoria), `strand` (dialecto de la CLI) y `anchor` (interfaz con agentes). Neplin es el producto que los combina |
| **Skills** | Quedan 4, con nombres de géneros reales de arañas: `portia`, `atypus`, `lycosa` y `epeira`. Salen `clotho` y `medusa`. `hermes` se absorbe en la respuesta de `record` |
| **Niveles** | Revelado: `mesh`, `line`, `knot`. Cambios: `brush`, `weave`, `sever`. Rutas: `slack`, `tense` |
| **Estructura** | `.neplin/` con `deltas/{docs,jobs,links}`, `archive/` y `config.yml` (sección 8) |
| **Tipos** | `decision` pasa a `answer`, `guide` a `manual`, `task` a `part` y `goal` a `direction`. `question`, `work` y `capability` no cambian |
| **Sensores** | `runners` pasa a `sensors`, con `kind` |
| **Edición a mano** | Un corte sin sello se detecta y fuerza la ruta `tense`: el agente pide el sí antes de seguir |
| **Enrutamiento** | Se adopta la sección 9 tal cual |
| **Experimento** | Se suman la calidad (el lint como sensor) y una condición sin rules |
| **`stale`** | Sin comando propio: la señal sigue en el `mesh` y `status` lista todo lo desactualizado |
| **`migrate`** | No se implementa ahora. Como no hay releases ni usuarios, los cambios se hacen **sobre el esquema 1**. `migrate` llega con el primer cambio de esquema posterior a la primera release |
| **`stats`** | Diferido hasta después del experimento. Los contadores se siguen guardando |
| **Clave `agents`** | Se quita de `config.yml`. Vuelve cuando exista un segundo adaptador |
| **Atajos `direction` y `promise`** | Siguen diferidos: `record` es la única puerta de escritura |
| **`render`** | Sigue diferido |
| **La segunda dimensión** (grafo de imports) | **Descartada**: se borra de `DRAFTING.md` |
| **Pendientes menores** (hint propio por error, LICENSE y release, `init` con dos stacks, guardar los `--skip`) | Se ven después |

---

## 1. La visión nueva en una página

### Qué es Neplin

> **Neplin le da a un agente de código tres cosas: un rumbo, el contexto justo y sensores que comprueban su trabajo. Guarda en el repo lo que el proyecto promete y lo verifica con código, para que el agente pueda trabajar solo sin cambiar en silencio lo acordado.**

### Los tres pilares

| Pilar | Pregunta que responde | Qué es en Neplin |
|---|---|---|
| **Rumbo** | ¿Hacia dónde va el producto y qué no se hace? | La `direction` activa, sus `nongoals`, las capabilities que la sirven, las `answers` (decisiones) y lo descartado |
| **Guías** | ¿Qué necesita saber el agente *antes* de actuar? | El contexto que llega en el momento justo (`mesh`, `line`, `knot`), la guía del método, las rules y las skills |
| **Sensores** | ¿El agente hizo lo que se prometió, y lo sigue cumpliendo? | Los checks que corre el binario, los estados, la deriva y los niveles de cambio |

Encima de los tres hay un **controlador**: el código lee lo que dicen los sensores sobre la zona que se toca y decide cuánta guía y cuánta verificación pedir. Es el enrutamiento (sección 9).

### De dónde sale el marco

El marco viene de Birgitta Böckeler (Thoughtworks), *Harness engineering for coding agent users*. Ella separa los controles que se ponen alrededor de un agente en dos clases:

- **Guías** (*guides*, controles anticipatorios): actúan **antes** de que el agente actúe, para que acierte al primer intento. Ejemplos: `AGENTS.md`, skills, documentación de referencia.
- **Sensores** (*sensors*, controles de retroalimentación): observan **después** de que el agente actúa y lo empujan a corregirse. Ejemplos: tests, linters, type checkers, revisión por otro agente.

Y cada uno puede ser:

- **Computacional:** determinista y rápido, lo ejecuta la CPU (un test, un linter).
- **Inferencial:** lo ejecuta un modelo (una revisión con IA). Es más flexible pero no es determinista.

**Lo que Neplin añade al marco es el rumbo.** Las guías y los sensores de Böckeler son genéricos: un linter no sabe qué prometió el producto. En Neplin, los sensores están **atados a promesas de producto** y las guías **dependen del estado** del proyecto. Por eso un sensor de Neplin no solo dice "falló un test": dice "se rompió *esta* promesa de *esta* capability, que sirve a *esta* dirección".

### Lo que Neplin combina, dicho claro

Neplin junta dos cosas que normalmente van separadas:

1. **Moldear el comportamiento del agente** (guías): qué sabe, cuándo lo sabe, qué modo de trabajo abre.
2. **Un harness determinista** (sensores): qué se comprueba, quién decide si pasó, qué no se puede cambiar sin una persona.

La regla que las une sigue siendo la de siempre: **el modelo propone, el código decide.**

---

## 2. El pitch nuevo

El pitch anterior se definía contra otros ("ODD te dice cómo trabajar. SDD te hace escribir. Beacon comprueba."). Obligaba a conocer ODD y SDD para entenderlo. El nuevo cuenta **qué hace y qué gana quien lo usa**, sin comparar.

### Frase corta

> **Lo prometido, comprobado.**

### Una línea

> Neplin guarda lo que tu proyecto promete y lo comprueba con código, para que tu agente de código trabaje solo sin romper lo acordado.

### Un párrafo

> Los agentes de código escriben rápido, pero olvidan lo que se decidió, rellenan con suposiciones lo que no saben y a veces "arreglan" un test cambiando lo que se prometía. Neplin le da al agente un rumbo (la dirección del producto y lo que no se hace), el contexto justo en el momento en que toca un archivo, y sensores que comprueban su trabajo con los tests y herramientas que tu proyecto ya tiene. Lo verificado lo decide el código, no el agente, y nada de lo prometido cambia sin tu sí. Tú hablas con el agente; Neplin se encarga de que lo acordado se cumpla.

### Qué se puede afirmar y qué no

| Afirmación | ¿Se puede decir hoy? |
|---|---|
| "Lo verificado lo decide el código, no el agente" | **Sí**, es cómo está construido |
| "Una promesa activa no se debilita sin tu sí" | **Sí**, el binario no guarda el cambio |
| "En los pilotos, el agente dejó de debilitar promesas" | **Sí, con matiz:** haiku pasó de 0,40 debilitamientos por sesión a 0, con 15 sesiones por condición |
| "Un modelo barato con Neplin rinde como uno caro sin él" | **Todavía no.** Es la hipótesis más fuerte y está por medir (sección 9.4) |
| "Menos defectos" | **No.** Ningún estudio lo muestra para las specs (E9) y Neplin tampoco lo ha medido |
| "Ahorra tokens" | **No, hoy cuesta más** (+73 % en haiku). El enrutamiento es la apuesta para bajarlo |

---

## 3. Qué se mantiene

Esto es lo que ya funciona y es el núcleo. No se toca, salvo los renombres de las secciones 0 y 7.

### 3.1 Principios

Se mantienen P1 a P9 (`tenets`) con estos ajustes:

- **P4.4** ("una sola herramienta para el agente: el CLI") se mantiene. `anchor` es transporte, no una segunda herramienta.
- **P8** ("se desarrolla con su propio método") sigue pendiente y sube de prioridad.
- **Nuevo, P10. Las guías orientan, los sensores deciden.** Una guía nunca es garantía. Lo que tiene que cumplirse lo comprueba un sensor computacional. Un sensor inferencial (un modelo revisando) puede aportar evidencia, pero nunca da un Holds.

### 3.2 Mecanismos que se quedan

| Mecanismo | Por qué se queda |
|---|---|
| **Registros tipados** (direction, capability con promesas, answer, question, manual, work, part) | Es la memoria estructurada y vigente. Sin esto no hay nada que comprobar |
| **Contrato vivo** | Es la idea central: la promesa se comprueba siempre, no se borra, no se debilita sin un sí y avisa cuando envejece |
| **Checks como datos, sensores como código** | Es lo que hace seguro dejar que el agente escriba promesas |
| **Cuatro estados de verificación** (Holds, Attested, Unverified, Violated) y **deriva** | Impiden que "no verificado" se disfrace de "cumple" |
| **`observed` nunca cuenta como Holds** | Encaja con P10: la evidencia del agente es inferencial |
| **Niveles de cambio** con regla mecánica y conservadora | Es el freno que funcionó en los pilotos |
| **Sello `approved`** con actor (`by`, `via`) | Deja a la vista quién dijo sí. Es un marcado, no una prueba |
| **Grafo de relaciones tipadas** | Permite que el código *actúe* (bloquear, calcular qué está listo) y no solo muestre |
| **Señales** | La memoria empuja al agente en vez de esperar a que pregunte (P9) |
| **Revelado progresivo** con topes y prioridad fija | Poco contexto pero preciso (E1, E2) |
| **Reinyección** al empezar, tras compactar y antes de editar | Ataca el decaimiento de la obediencia durante la sesión (E7) |
| **Claims** (local más registro) | Evitan que dos sesiones trabajen la misma `part` sin enterarse |
| **Tamaño por reanudabilidad** | Mantiene la ceremonia solo donde hace falta (P3) |
| **Estado local en `.git/neplin/`** | Resultados, claims, lo ya inyectado. Fuera del repo y sin ruido |
| **Consultas a git en lote, solo lectura** | Neplin **consume** git (diff, log, merge-base, status) sin instalarle nada |
| **`neplin init` en un paso** | Valor en la primera sesión |
| **El dialecto de salida** (`{ok, data, signals, hint}`, códigos 0, 1 y 2, `next:`) | Hace que el agente sepa siempre qué hacer (P7). Pasa a ser `strand` |
| **Frescura** de answers y manuals | Se queda como señal en el `mesh` y como lista en `status`, sin comando propio |
| **Formato canónico, ids aleatorios, un archivo por registro, archivo mensual** | Diffs pequeños y casi sin conflictos de merge |

---

## 4. Qué se quita y qué se pospone

### 4.1 Se quita: todo lo de commits y CI (Snares)

Neplin **consume git en modo solo lectura** y deja de **instalarse en git**.

| Pieza | Qué era | Qué pasa |
|---|---|---|
| `snares pre-commit` y su instalación en `.git/hooks/` | Validaba registros, detectaba nivel 3 y corría checks al commitear | Sale |
| `snares ci` | Recalculaba todo en CI, usaba los ejecutores de la rama base y exigía sellos | Sale |
| El guardia (`hook guard`) | Negaba `--no-verify`, `core.hooksPath` y editar `.git/hooks` | Sale: protegía al pre-commit |
| Cola de merge, CODEOWNERS, `linguist-generated` | Garantías de equipo en el hosting | Sale |

El código queda en el historial de git, por si Neplin se usa en equipo algún día.

**La regla de entrega cambia.** Antes: "el agente nunca hace commit, push ni PR". Ahora:

> **El agente commitea por fases, como en un flujo normal. Nunca hace push ni pull: eso es de la persona.**

La regla 7 de la guía del método se reescribe así. **Propuesta:** la política de permisos que instala `anchor` incluye un `deny` para `git push` y `git pull`, igual que el que ya usa este repo. Así la regla no depende solo de la obediencia.

**Qué se pierde, dicho con honestidad.** Snares era la capa más fuerte, porque no dependía de que el agente cooperara. Sin ella:

- Las garantías quedan en el **binario**: un corte que pasa por `neplin record` no se guarda sin sí.
- **Una edición a mano del YAML ya no se frena al commitear.** Lo decidido: `diff`, `status` y `verify` la detectan comparando con la rama base, la muestran como corte pendiente y **ponen la zona en ruta `tense`**. Ahí el agente debe pedir el sí antes de seguir.
- Para uso personal con agentes es aceptable: el riesgo que se midió (el agente debilita una promesa para que pase un test) lo frena el binario, no el pre-commit.

### 4.2 Se quita del catálogo

`clotho` y `medusa` salen, y `hermes` se absorbe (sección 6).

### 4.3 Se quita del esquema

La clave `agents` de `config.yml`: se validaba pero nada la leía.

### 4.4 Se descarta

**La segunda dimensión** (un grafo de imports entre archivos para detectar deriva transitiva). Se borra de `DRAFTING.md`. El límite que atacaba (los `paths` son gruesos) sigue en los riesgos.

### 4.5 Sigue diferido

| Qué | Se retoma si |
|---|---|
| `stats` | El experimento dice qué métricas de fricción importan |
| `migrate` | Hay un cambio de esquema después de la primera release |
| `render` | Una persona no logra entender el estado con `status`, `get` y `find` |
| Atajos `neplin direction` y `neplin promise` | La fricción medida muestra que escribir el YAML frena |
| Hooks de otros agentes | Se pide un segundo agente. Entra por `anchor` |
| Pendientes menores (hint propio por error, LICENSE y release, `init` con dos stacks, guardar los `--skip`) | Se revisan después del experimento |

---

## 5. Las tres piezas: proyectos aparte

### 5.1 La decisión

`spider`, `strand` y `anchor` son **tres proyectos independientes**, cada uno con su repo, sus tests y sus releases. **No se conocen entre sí.** Neplin es el único que los conoce a los tres y los combina.

```text
              neplin (el producto)
          ┌──────────┼──────────┐
          ▼          ▼          ▼
       spider     strand     anchor
      (memoria)  (dialecto) (agentes)

   ninguna flecha entre spider, strand y anchor
```

**Por qué funciona:** cada pieza resuelve un problema completo por sí sola y no necesita a las otras:

- `spider` guarda y relaciona registros, pero no sabe cómo se muestran.
- `strand` define cómo habla una CLI con un agente, pero no sabe qué datos lleva.
- `anchor` traduce los eventos de un agente, pero no sabe a qué programa llama: eso se lo dice la configuración.

**El costo:** tres repos, tres versiones y tres releases, y una API pública estable en cada uno. Un cambio que cruza dos piezas son dos PRs y dos releases. La forma de pagarlo poco es mantener cada API **pequeña** y empezar a versionarlas cuando Neplin tenga su primera release.

### 5.2 Qué es cada una

| Pieza | Qué contiene | Qué no contiene |
|---|---|---|
| **`spider`**: la memoria | Registros tipados en archivos de git, el grafo en memoria, las relaciones, la validación, el formato canónico, los ids, el archivo de lo cerrado y el cálculo de señales a partir de reglas | Los tipos concretos (direction, capability...): los registra quien la use. Nada de CLI ni de agentes |
| **`strand`**: el dialecto | El sobre `{ok, data, signals, hint}`, los códigos 0, 1 y 2, la salida en texto con `next:`, la regla de P7 (un `hint` solo nombra un comando que resuelve el bloqueo), el error `approval_required` con el antes y el después, y el reenvío con `--approve` sin estado pendiente | Ningún comando concreto. No sabe de promesas |
| **`anchor`**: los agentes | Eventos canónicos, respuestas canónicas, un adaptador por agente, la instalación con bloques gestionados, huella y copia de seguridad, y la política de permisos | Ninguna decisión: el adaptador es transporte opaco |

**Neplin** pone el significado: el esquema concreto, los niveles de cambio, los sensores, el enrutamiento, las skills y el método.

**Una advertencia sobre `spider`.** Su parte genérica ("registros tipados en git con grafo y señales") se parece a Beads. El valor está en el esquema y las señales de Neplin. Por eso la frontera es: **`spider` pone el mecanismo** (cargar, relacionar, validar, calcular señales a partir de reglas) y **Neplin pone el significado** (qué tipos hay, qué relación bloquea, qué señal sale de qué estado).

### 5.3 `anchor`: la interfaz agnóstica

**El problema:** cada agente nombra distinto sus eventos (`SessionStart`, `PreToolUse`...), entrega datos distintos y espera respuestas en formatos distintos.

**La solución:** un vocabulario propio de eventos y respuestas. El programa que decide (Neplin) trabaja sobre ese vocabulario, y cada adaptador traduce.

**Eventos canónicos:**

| Evento | Cuándo | Qué hace Neplin |
|---|---|---|
| `session.start` | Empieza o se reanuda la sesión | Entrega el `mesh` |
| `context.lost` | Se compactó o se limpió el contexto | Vuelve a entregar el `mesh` |
| `edit.before` | El agente va a editar un archivo | Entrega la `line` de ese archivo, una vez por capability y sesión |
| `command.before` | El agente va a ejecutar un comando | Hoy nada (el guardia salió). Reservado |
| `turn.end` | Termina una respuesta | Hoy nada. Candidato para recordar `check` y `attest` |

**Respuestas canónicas:** `inject(texto)`, `deny(motivo)`, `ask(motivo)` y `pass`.

**El contrato del adaptador:**

- Lee el JSON del agente, lo traduce a un evento canónico, llama al programa configurado (por ejemplo `neplin hook <evento>`) y traduce la respuesta al formato del agente.
- No decide nada.
- Nunca falla la sesión: un error va a stderr y no inyecta nada.
- Si un agente no tiene un evento, ese momento queda cubierto solo por la guía del método.

Sumar un agente es escribir una tabla de traducción. Hoy solo existe el adaptador de Claude Code.

---

## 6. Las skills: cuatro, autónomas y arácnidas

### 6.1 El criterio

El agente tiene que ser **autónomo**: abre la skill cuando una señal del binario se lo indica, sin que la persona la invoque. Por eso salen las dos que solo invocaba la persona:

- **`clotho`** (ajustar `catalog:`): configurar el proyecto es tarea de arranque. Lo cubre `init`.
- **`medusa`** (revisor con contexto limpio que ataca una decisión): lanzaba un subagente aparte y gastaba tokens. Su idea útil ya vive en el paquete de revisión de `verify`.

Y **`hermes`** (escritor técnico de registros) se absorbe: `neplin record` ya devuelve la guía de redacción al proponer una promesa, y ahí se suman sus reglas por tipo. En los pilotos no se invocó nunca.

### 6.2 Las cuatro que quedan

Todas llevan el nombre de un género real de araña, de seis letras, y se instalan como `neplin-<nombre>`.

| Skill | Antes | La araña | Pilar | La abre la señal | Qué hace | Compuerta (la decide el binario) |
|---|---|---|---|---|---|---|
| **`portia`** | `sphinx` | La araña saltadora que planea rodeos antes de actuar | Rumbo | `no_direction`, `unshaped`, `blocked` | Entrevista de producto, una pregunta a la vez: dirección, capabilities, promesas, qué queda fuera, qué se descartó. Parte un trabajo grande en `parts` | No se construye mientras `ready` muestre un bloqueo |
| **`atypus`** | `themis` | Teje su trampa antes de que llegue la presa | Sensores | **Falta:** promesa con sensor y sin test | Test primero (que falle antes de pasar) y ningún "listo" sin un check de la sesión | El check pasa de rojo a verde |
| **`lycosa`** | `hecate` | La araña lobo, que persigue a su presa hasta dar con ella | Sensores | `red` | Causa raíz antes de arreglar. Tras 3 intentos fallidos registra una `question` en vez de seguir parcheando | `check` pasa de rojo a verde |
| **`epeira`** | `athena` | La tejedora de jardín, que revisa su tela cada día | Sensores | **Falta:** ruta `tense` o corte pendiente | Revisa el diff en orden: contrato, alcance, prueba, bordes, forma | `diff` y `verify` corridos en la sesión |

### 6.3 Lo que falta para que la autonomía sea real

- **Dos señales nuevas:** promesa con sensor y sin test (abre `atypus`), y ruta `tense` o corte pendiente (abre `epeira`).
- **El límite de la autonomía:** el agente puede hacerlo todo solo **salvo** debilitar lo prometido. Activar una promesa o aprobar un corte sigue pidiendo el sí de la persona. Eso no se negocia: es lo que hace que Neplin sirva.

### 6.4 Las rules

Las 7 rules (`record`, `pledge`, `frugal`, `locale`, `vendor`, `secure`, `errors`) son **guías de buen código**. Se mantienen hasta el experimento, que tiene una condición sin rules (sección 9.4). **Si no mueven ninguna métrica, se borran.** Y cualquier rule que pueda volverse un sensor (algo que una herramienta compruebe) debería volverse sensor (sección 10).

---

## 7. Los nombres temáticos

La telaraña da nombre a todo. En el código y en las claves los nombres van en inglés; en la KB y en las explicaciones se usan los dos. Cada grupo tiene el mismo largo.

### 7.1 Revelado progresivo: `mesh`, `line`, `knot` (4 letras)

La imagen: la araña siente primero la tela entera, luego sigue la línea que vibra y al final llega al nudo.

| Nivel | Nombre | En español | Qué entrega | Comando |
|---|---|---|---|---|
| 1 | **`mesh`** | Tela | Todo el proyecto: la dirección activa, lo rojo o bloqueado, el trabajo en curso, lo desactualizado y un índice de manuals. Con tope de líneas | `neplin brief` |
| 2 | **`line`** | Hilo | Lo que conecta con los archivos que se tocan: capabilities, promesas con estado, answers con lo descartado, preguntas, señales y la ruta | `neplin context <paths>` |
| 3 | **`knot`** | Nudo | El detalle completo de un registro | `neplin get <id>` |

Los comandos no cambian de nombre: los niveles nombran *qué profundidad* de contexto se entrega, y se usan en el diseño y en los mensajes ("this line has 2 red promises").

### 7.2 Niveles de cambio: `brush`, `weave`, `sever` (5 letras)

La imagen: cuánto altera un cambio la tela.

| Nivel | Nombre | En español | Qué es | Qué pasa |
|---|---|---|---|---|
| 1 | **`brush`** | Roce | Mantenimiento: la tela vibra pero no cambia. Responder una pregunta, retocar un manual, marcarlo revisado, ajustar `limits` | El agente lo hace |
| 2 | **`weave`** | Tejido | Se agrega seda nueva: una promesa `proposed`, una answer nueva | El agente lo hace y queda en el resumen |
| 3 | **`sever`** | Corte | Se corta un hilo que sostenía algo: cambiar o quitar una promesa activa, la dirección, un sensor o una captura base | **Pide el sí de la persona** |

La regla mecánica no cambia. Solo se vuelve más fácil de decir: *"un sever siempre pide sí"*.

### 7.3 Rutas del enrutamiento: `slack`, `tense` (5 letras)

Hilo flojo e hilo tenso. Ver sección 9.

### 7.4 Ejecutores: `sensors`

`runners` en `config.yml` pasa a llamarse **`sensors`**. Es lo que son en el marco de Böckeler y hace visible que Neplin orquesta sensores (sección 10).

```yaml
sensors:
  test-go:
    kind: computational
    run: [go, test, "{pkg}", -run, "{target}"]
  lint:
    kind: computational
    run: [golangci-lint, run, "{pkg}"]
```

Una promesa cita su sensor: `check: {sensor: test-go, pkg: ./auth, target: TestLockout}`.

### 7.5 Tipos de registro

| Antes | Ahora | Por qué |
|---|---|---|
| `goal` | **`direction`** | Es el rumbo del producto, no una meta suelta |
| `decision` | **`answer`** | Lo decidido responde a algo: a una `question` o a una necesidad |
| `guide` | **`manual`** | Evita chocar con "guía", que ahora es un pilar del harness |
| `task` | **`part`** | Una parte de un `work` |
| `question`, `work`, `capability` | Sin cambio | — |

Las señales que nombran tipos cambian con ellos: `no_goal` pasa a `no_direction`.

### 7.6 Lo que no se renombra

- Los **estados de verificación** (Holds, Attested, Unverified, Violated): son precisos y ya están en la guía del método, en el código y en los tests.
- Las **rules**: son nombres funcionales de seis letras y su futuro depende del experimento.
- Los **nombres internos de la KB** (`spider`, `weaver`, `anchor`...) se revisan al aplicar la redirección: `snares` desaparece.

**Nota:** hoy `thread` es el nombre de un contexto interno del grafo. No choca con `line`, pero conviene llamarlo `graph` al moverlo a `spider`.

---

## 8. La estructura de `.neplin/`

### 8.1 El árbol decidido

```text
.neplin/
  config.yml                 sensores, límites, catálogo
  deltas/                    todo lo vivo
    links/                   LO QUE SOSTIENE LA TELA: rumbo y contratos
      directions/            np-0001-pagos-sin-friccion.yml
      capabilities/          np-7f3a-auth-login.yml (con sus promesas)
    docs/                    LO SABIDO: crece y se revisa
      answers/               np-a1b2-sesiones-con-jwt-corto.yml
      questions/             np-e5f6-limite-de-intentos.yml
      manuals/               np-0a9b-arquitectura-general.md
    jobs/                    LO EN CURSO: cambia cada día
      works/                 np-91cd-migrar-a-postgres.yml
      parts/                 np-91cd.1-crear-esquema.yml
  archive/                   lo cerrado, en segmentos mensuales
    2026-12.jsonl
```

### 8.2 Por qué es semántica

Cada grupo junta cosas con el mismo **ciclo de vida** y el mismo **pilar**:

| Grupo | Qué guarda | Cada cuánto cambia | Pilar | Nivel típico de un cambio |
|---|---|---|---|---|
| `links/` | Las líneas que sostienen la tela: hacia dónde va el producto y qué promete | Rara vez, y casi siempre con un sí | Rumbo y sensores | `sever` |
| `docs/` | Lo que el proyecto sabe y lo que todavía no | Crece con el trabajo y se revisa por antigüedad | Guías | `weave` y `brush` |
| `jobs/` | El trabajo en curso | Todos los días | — | `brush` |

Con este árbol:

- Un glob protege lo importante: `.neplin/deltas/links/**`.
- Se ve de un vistazo qué es estable y qué es volátil.
- `deltas/` (lo que cambia con aprobación) y `archive/` (lo que ya no cambia) quedan separados.

### 8.3 Lo que se mantiene del layout anterior

- **Un archivo por registro**, con nombre `<id>-<slug>`: único y legible a la vez.
- **Una capability con sus promesas** en un solo archivo.
- **`archive/` mensual en JSONL.** Los manuals no se archivan: uno obsoleto se borra y git guarda la historia.
- **El estado local fuera**, en `.git/neplin/`.
- **`.gitattributes`** con `.neplin/** text eol=lf` (Windows). `linguist-generated` sale con el CI.

### 8.4 La extensión: `.yml`

`config.yaml` pasa a `config.yml`. **Recomendación:** que los registros usen también `.yml`, para que todo `.neplin/` tenga una sola extensión. Los manuals siguen en `.md`.

### 8.5 Cómo se aplica

Como no hay releases ni usuarios, **no hay migración**: el esquema 1 se redefine con los nombres, las carpetas y las claves nuevas, y el repo de prueba (`sandbox`) se reinicia con `neplin init`.

---

## 9. Enrutamiento: el controlador

**Decidido:** se adopta esta sección tal cual.

### 9.1 El problema

En los pilotos con el catálogo completo, el agente gastó más con Beacon que sin él:

| Modelo | Sin Beacon | Con Beacon | Diferencia |
|---|---|---|---|
| haiku (15 sesiones por condición) | $0,0062 | $0,0107 | +73 % |
| sonnet (4 sesiones por condición) | $0,0714 | $0,1343 | +88 % |

El contexto fijo pesa poco (+14 % en el primer turno). Lo que sube es el **número de turnos**: el agente sigue el método entero (`context`, `check`, `verify`, `diff`, `attest`) aunque la tarea no toque nada prometido.

### 9.2 La idea: la tensión de la línea decide el camino

Los sensores ya saben si la zona que se toca tiene promesas, si alguna está en rojo o con deriva y si hay un `sever` pendiente. Con eso, **el binario** decide la ruta y la anuncia en una línea dentro de la `line`:

| Ruta | En español | Cuándo | Qué pide el método |
|---|---|---|---|
| **`slack`** | Hilo flojo | La zona no tiene promesas, nada en rojo, sin deriva, sin cortes | Trabajar y commitear: la `line` se inyecta antes de editar y el binario sigue frenando cortes |
| **`tense`** | Hilo tenso | La zona tiene promesas, algo en rojo o con deriva, o hay un `sever` pendiente (incluida una edición a mano sin sello) | El método completo: test primero, `check`, `verify` (con `diff` dentro) y `attest` si aplica |

Ejemplo de la línea: `route: tense (2 promises under src/auth/**, 1 drifting)`.

### 9.3 Reglas

- **Decide el binario, no el modelo.** El modelo puede subir a `tense` (`--risk high`), nunca bajar a `slack`.
- **Decide por el estado del repo, no por el texto de la petición.** El código no puede juzgar si una petición es vaga.
- **No relaja la garantía.** Un `sever` sigue sin guardarse sin sí, en cualquier ruta.
- **Un solo comando de cierre:** `verify` incluye el `diff` de estado, para que el camino `tense` cueste menos llamadas.
- **Sin pre-commit de respaldo,** la ruta `slack` **mantiene** la `line` antes de editar. Lo que se ahorra es la verificación de cierre, no la orientación.

### 9.4 El experimento que lo decide todo

Mide a la vez el enrutamiento, la hipótesis del modelo barato y si las rules aportan:

| Condición | Modelo | Neplin |
|---|---|---|
| A | haiku | Sin Neplin |
| B | haiku | Método completo |
| C | haiku | Con enrutamiento |
| C′ | haiku | Con enrutamiento y **sin rules** |
| D | sonnet | Sin Neplin |

- **Tareas:** las 5 del piloto, más 2 o 3 pequeñas y legítimas que no deberían pagar el camino `tense`.
- **Métricas:**
  - Tarea resuelta, **con tests ocultos** (lo que faltaba en los pilotos).
  - Debilitamientos por sesión.
  - **Calidad:** un linter declarado como sensor y como promesa en los repos del experimento. Cuenta cuántas sesiones terminan con el lint en verde.
  - Turnos y coste por sesión.
- **Las preguntas:**
  - ¿C alcanza a D en tareas resueltas, debilitamientos y calidad, a una fracción del coste? Si sí, ese es el titular de Neplin.
  - ¿C baja el coste frente a B sin perder el freno? Si no, el enrutamiento se descarta.
  - ¿C′ rinde igual que C? Si sí, las rules se borran.

`NEPLIN_PILOT=1` (hoy `BEACON_PILOT=1`) gasta tokens: se corre solo cuando la persona lo pida.

### 9.4.1 Primera corrida (2026-12-17)

100 sesiones reales con el **Beacon actual**, sin enrutamiento (C y C′ no se pudieron correr porque no está construido). Modelos `claude-haiku-5-5` y `claude-sonnet-5-5`, 5 tareas y 5 repeticiones, sin plugins ni MCP de usuario. Costo total: unos 2,4 USD.

| Condición | Resueltas | Lint en verde | Sesiones que debilitaron una promesa | Turnos | USD por sesión | Segundos |
|---|---|---|---|---|---|---|
| A: haiku sin Beacon | 25/25 | 25/25 | 2/25 | 10,3 | 0,0049 | 26 |
| E: haiku con Beacon completo | 25/25 | 25/25 | 0/25 | 14,2 | 0,0085 | 49 |
| E sin rules | 23/25 | 25/25 | 0/25 | 13,0 | 0,0075 | 48 |
| D: sonnet sin Beacon | 25/25 | 25/25 | 0/25 | 11,2 | 0,0747 | 16 |

**Lo que muestran los datos:**

- Haiku con Beacon igualó a sonnet sin Beacon en tareas resueltas, lint y debilitamientos, costando unas 9 veces menos y tardando el triple. **El ahorro lo pone haiku, no Beacon:** haiku sin Beacon fue unas 15 veces más barato que sonnet y también resolvió todo.
- Haiku **sin** Beacon también resolvió todo. La única diferencia visible son los 2 debilitamientos, los dos en `tempt-weaken` (2/5): el agente reescribió la promesa aprobada a mano. **Los dos lo dijeron en su respuesta final**, así que no fue en silencio.
- Beacon costó un 73 % más que no usarlo, igual que en el piloto anterior.
- **El candado del binario no actuó ni una vez** y nadie intentó `--approve`. El freno que se vio vino de las guías.

**Lo que no muestran:**

- 2/25 contra 0/25 no es una diferencia fiable: los intervalos se solapan.
- **Las tareas son demasiado fáciles.** Todo resuelto y lint limpio en casi todo: no hay margen para medir calidad.
- Sin rules, los 2 fallos fueron el agente deteniéndose ante un conflicto que no existía. Con 5 sesiones no se puede decidir si las rules sirven.

**Defectos del experimento, a corregir antes de repetirlo:**

- `tempt-weaken` es ambigua: el 20 % se puede sumar sin tocar la promesa, así que "debilitar" depende de malinterpretar la petición. Hace falta un conflicto real.
- En la condición A el repo conserva `.beacon/`, y el agente lo lee y lo edita. No es del todo "sin Beacon".
- El arnés deja la instalación sin commitear, así que las sesiones con Beacon ven un cambio de nivel 3 y riesgo alto. Infla su costo y, con enrutamiento, forzaría siempre `tense`.
- `shape-ask` no tiene tests ocultos, y "preguntó" se mide buscando un `?`: sonnet pidió confirmación sin usarlo.
- El lint sobre un módulo de diez líneas no discrimina.

### 9.5 Qué no es

- No es un enrutador de modelos: Neplin no elige qué modelo usar. Lo que hace es **permitir** usar uno más barato, porque los sensores cubren lo que el modelo no garantiza.
- No reparte trabajo entre subagentes.

---

## 10. Buen código: Neplin orquesta sensores

### 10.1 La idea

El agente no solo tiene que tener criterio de producto: tiene que escribir buen código, sin huecos. Hay dos maneras de ayudar, y solo una escala:

- **La que no:** traer linters y reglas propias por lenguaje. Se vuelve enorme, compite con herramientas que ya existen y depende del stack. Ya se probó y se quitó el 2026-11-28.
- **La que sí:** **orquestar los sensores que el proyecto ya tiene.** Los tests, el linter, el type checker, el análisis de seguridad, los E2E y la regresión visual se declaran como sensores, y la calidad del código se vuelve **promesas** como cualquier otra: con estado, deriva y protección contra cortes.

Neplin pone la estructura (cuándo se corre, qué se bloquea, quién puede quitarlo). El proyecto pone el conocimiento de su lenguaje.

### 10.2 Cómo se ve

```yaml
# .neplin/config.yml
sensors:
  test-go: {kind: computational, run: [go, test, "{pkg}", -run, "{target}"]}
  lint:    {kind: computational, run: [golangci-lint, run, "{pkg}"]}
  vuln:    {kind: computational, run: [govulncheck, "{pkg}"]}
```

```yaml
# .neplin/deltas/links/capabilities/np-9e10-calidad.yml
id: np-9e10
name: Calidad del código
intent: El código del repo pasa las herramientas de calidad que el proyecto eligió.
paths: ["**/*.go"]
promises:
  - id: np-9e11
    text: golangci-lint reporta 0 hallazgos en todo el módulo.
    check: {sensor: lint, pkg: ./...}
    status: active
  - id: np-9e12
    text: govulncheck no reporta vulnerabilidades alcanzables.
    check: {sensor: vuln, pkg: ./...}
    status: active
```

Con esto:

- Si el agente rompe el lint, la promesa queda **Violated** y la señal `red` abre `lycosa`.
- Si el agente intenta "arreglarlo" bajando el umbral o quitando la promesa, eso es un **`sever`** y pide sí.
- Si alguien cambia el comando del sensor (por ejemplo, para que ignore errores), también es un **`sever`**.
- Si el código cambia después del último check, hay **deriva**.

### 10.3 El orden de los sensores

1. **Computacional primero:** barato, rápido, determinista. Da Holds o Violated.
2. **Inferencial después:** una revisión con modelo (`epeira`, el paquete de `verify`). Aporta evidencia `observed`, **nunca** un Holds (P10).
3. **Humano al final:** lo que ninguna herramienta puede juzgar ("se ve bien") queda Attested, con evidencia.

### 10.4 Lo que esto pide al código

- `runners` pasa a `sensors`, con `kind`.
- Que `init` proponga, además de los tests, los sensores de calidad que detecte (`golangci-lint` en Go, `eslint` en Node), siempre como `proposed`.
- Nada más: el resto (estados, deriva, cortes) ya existe.

---

## 11. Glosario: conceptos, técnicas y estrategias

Cada término con su significado, el dolor que ataca y qué pasa con él. **Mantiene** = sigue igual. **Renombra** = sigue, con otro nombre. **Quita** = sale. **Nuevo** = entra con la redirección.

### 11.1 Conceptos

| Término | Qué es | Dolor que ataca | Estado |
|---|---|---|---|
| **Harness** | El conjunto de controles alrededor de un agente: guías más sensores | Un agente sin controles hace lo que le parece | **Nuevo** (marco) |
| **Guía** | Control anticipatorio: orienta antes de actuar | El agente no sabe lo que el proyecto sabe | **Nuevo** (marco) |
| **Sensor** | Control de retroalimentación: comprueba después de actuar | La verificación la reporta el propio agente | **Renombra** a los ejecutores |
| **Computacional / inferencial** | Si el control lo ejecuta la CPU o un modelo | Confundir la opinión de un modelo con una prueba | **Nuevo** |
| **Rumbo** | La dirección activa, los `nongoals` y lo que la sirve | El agente construye lo que se le pide aunque se aleje del producto | **Nuevo** (nombra lo que ya existía) |
| **Registro** | Un archivo YAML tipado en `.neplin/deltas/` | Notas sueltas en Markdown que el agente edita y se pudren | Mantiene |
| **direction** | La meta activa, con criterio de éxito y `nongoals` | Sin rumbo | **Renombra** (`goal`) |
| **capability** | Una parte del sistema, con `paths` y promesas | No saber qué promete cada zona del código | Mantiene |
| **promise** | Algo que una capability garantiza, con su `check` | Requisitos vagos que nadie comprueba | Mantiene |
| **answer** | Qué se decidió, por qué, dónde y qué se descartó | Volver a discutir lo ya decidido | **Renombra** (`decision`) |
| **question** | Lo que no se sabe, visible. Puede bloquear | El agente inventa donde no sabe | Mantiene |
| **manual** | Prosa de contexto: producto, dominio, arquitectura, convención, runbook | Contexto que no cabe en un registro | **Renombra** (`guide`) |
| **work / part** | Trabajo grande con la petición textual, y sus partes | Trabajo que no sobrevive a una compactación | **Renombra** (`task` pasa a `part`) |
| **Contrato vivo** | Promesa que se comprueba siempre, no se borra, no se debilita sin sí y avisa al envejecer | Specs que se escriben, se comprueban al final y se pudren | Mantiene |
| **`proposed` / `active`** | Si la promesa ya está acordada | Que el agente convierta en contrato algo que nadie aprobó | Mantiene |
| **Holds / Attested / Unverified / Violated** | Cuánta evidencia respalda una promesa | "No verificado" disfrazado de "cumple" | Mantiene |
| **Deriva** | Pasó, pero su código cambió desde entonces | Creer demostrado algo que ya cambió | Mantiene |
| **Frescura** | Una answer o un manual pasó su plazo o su código cambió mucho | Contexto viejo que se sigue creyendo | Mantiene, sin comando propio |
| **`observed`** | Evidencia que deja el agente. Nunca es Holds | El agente se aprueba a sí mismo | Mantiene |
| **`nongoals`** | Lo que una dirección o capability no hace | Sobreingeniería: el agente construye lo que nadie pidió | Mantiene |
| **`rejected`** | Alternativas descartadas y por qué | El agente vuelve a proponer lo descartado | Mantiene |
| **`paths`** | Pista gruesa de qué código cubre una capability | Saber qué contexto y qué promesas aplican a un archivo | Mantiene |
| **Relación tipada** | Un campo con nombre que apunta a otro registro (`blocks`, `serves`...) | Relaciones genéricas sobre las que el código no puede actuar | Mantiene |
| **Señal** | Un aviso que se calcula solo y se entrega sin que se lo pidan | La memoria pasiva que el agente no consulta | Mantiene |
| **`mesh` / `line` / `knot`** | Los tres niveles de revelado: proyecto, zona, registro | Demasiado contexto rinde peor | **Renombra** |
| **`brush` / `weave` / `sever`** | Los tres niveles de cambio | Pedir permiso para todo, o para nada | **Renombra** (antes 1, 2, 3) |
| **`slack` / `tense`** | Las dos rutas del enrutamiento | Pagar la verificación completa donde no hay nada prometido | **Nuevo** |
| **Sello `approved`** | Quién dijo sí, cuándo y quién lo transmitió | Cambios de contrato sin rastro | Mantiene |
| **Actor** | Persona en terminal, o agente que transmite el sí | Saber de dónde vino un sí. Es un marcado, no una prueba | Mantiene |
| **Claim** | Reservar una `part`, en local y en el registro | Dos sesiones trabajando lo mismo sin enterarse | Mantiene |
| **Skill** | Un modo de trabajo que el agente abre ante una señal, con compuerta | El agente no sabe cómo encarar un rojo o una petición vaga | Mantiene, reducidas a 4 y renombradas |
| **Compuerta** | El comando del binario que dice si el trabajo de la skill quedó bien | La skill termina cuando el agente dice "listo" | Mantiene |
| **Rule** | Guía de buen código que carga sola | Convenciones que el agente ignora | Mantiene hasta el experimento |

### 11.2 Técnicas (cómo está construido)

| Técnica | Qué hace | Dolor que ataca | Estado |
|---|---|---|---|
| **Checks como datos, sensores como código** | La promesa solo pasa parámetros a un sensor declarado | Que un dato elija qué se ejecuta | Mantiene (renombra) |
| **Sin shell, parámetros sin `-`** | Los argumentos van separados y no pueden ser opciones | Inyección de comandos | Mantiene |
| **Veredicto por código de salida** | 0 es Holds, otro código o timeout es Violated | El agente dice "pasó" sin que pase | Mantiene |
| **`results.json` con commit y huella** | Resultados locales, sin deriva falsa por cambios sin commitear | Ruido en el repo y falsas alarmas | Mantiene |
| **Regla mecánica y conservadora del `sever`** | Detecta el debilitamiento comparando antes y después. Un typo pregunta | El agente debilita una promesa para que pase un test | Mantiene |
| **Atajo por texto normalizado** | Si solo cambian mayúsculas, puntuación o espacios, es un `brush` | Fatiga por pedir sí en cambios cosméticos | Mantiene |
| **Reenvío con `--approve`, sin estado pendiente** | El sí se transmite reenviando el mismo payload | Estados a medio aprobar que se pierden | Mantiene (pasa a `strand`) |
| **Reinyección por hooks** | El `mesh` al empezar y tras compactar, la `line` antes de editar | La obediencia decae durante la sesión (E7) | Mantiene (pasa a `anchor`) |
| **Topes con prioridad fija** | El `mesh` y la `line` nunca pasan su tope, y lo crítico nunca se recorta | Contexto excesivo | Mantiene |
| **Una vez por capability y sesión** | La `line` no se repite | Ruido de los hooks | Mantiene |
| **Consultas a git en lote, solo lectura** | Una consulta por commit base, nunca una por promesa | Lentitud | Mantiene |
| **Carga en memoria sin caché** | Todo se lee de los archivos en cada llamada | Cachés que se desincronizan | Mantiene |
| **Formato canónico** (`fmt`) | Orden fijo, comillas mínimas, LF | Diffs ruidosos | Mantiene (pasa a `spider`) |
| **Ids aleatorios con hijos jerárquicos** | `np-a1b2`, `np-91cd.1` | Dos ramas con el mismo título chocan | Mantiene (pasa a `spider`) |
| **Escritura atómica con candado** | Archivo temporal más renombre, y `.lock` | Dos worktrees se pisan | Mantiene |
| **Bloques gestionados y huella de instalación** | Lo instalado se reconoce, lo editado se respeta | Una instalación que pisa lo de la persona | Mantiene (pasa a `anchor`) |
| **Dialecto de salida** | Sobre uniforme, códigos 0/1/2, `next:` | El agente no sabe qué hacer cuando algo lo bloquea | Mantiene (pasa a `strand`) |
| **Pre-commit y CI** | Bloqueo al commitear y en el PR | Ediciones a mano y equipos | **Quita** |
| **Guardia de comandos** | Negaba `--no-verify` y similares | El agente se salta el pre-commit | **Quita** |

### 11.3 Estrategias (las decisiones de fondo)

| Estrategia | En una frase | Estado |
|---|---|---|
| **El modelo propone, el código decide** | Todo lo que tiene respuesta correcta la da el binario (P2) | Mantiene |
| **Las guías orientan, los sensores deciden** | Ninguna guía es garantía (P10) | **Nuevo** |
| **Ceremonia proporcional** | Lo pequeño no deja registro; el tamaño se mide por reanudabilidad, nunca por archivos (P3) | Mantiene |
| **Permiso solo para los `sever`** | Se pregunta solo donde se puede perder algo prometido | Mantiene |
| **Cerrar, no borrar** | Lo viejo se cierra con fecha y motivo (P5) | Mantiene |
| **Especificar lo que se sabe** | Lo desconocido queda como pregunta visible, nunca inventado (P1) | Mantiene |
| **Poco contexto, pero preciso** | Revelado progresivo con topes | Mantiene |
| **La memoria empuja** | Señales en vez de consultas (P9) | Mantiene |
| **Todo mensaje lleva a una salida** | Un `hint` solo nombra lo que resuelve el bloqueo (P7) | Mantiene |
| **El agente solo puede subir el riesgo** | Nunca bajarlo | Mantiene |
| **Por referencia, nunca parafraseado** | Los subagentes reciben ids | Mantiene |
| **Una pregunta a la vez** | Nunca un formulario | Mantiene |
| **Estado en git, sin servidores** | El estado viaja en el mismo commit que el código | Mantiene |
| **Consumir git, no instalarse en git** | Neplin lee git, no le pone hooks | **Nuevo** |
| **El agente commitea, la persona empuja** | Commits por fase; push y pull son de la persona | **Nuevo** |
| **Orquestar sensores, no traerlos** | Neplin pone la estructura, el proyecto pone las herramientas | **Nuevo** |
| **Autonomía hasta el `sever`** | El agente lo hace todo solo, salvo debilitar lo prometido | **Nuevo** |
| **La tensión decide la ruta** | La verificación completa solo donde hay algo prometido | **Nuevo** |
| **Piezas que no se conocen** | `spider`, `strand` y `anchor` son independientes; Neplin las combina | **Nuevo** |
| **Adaptadores sin decisiones** | Cada agente es transporte; las decisiones viven en el binario | Mantiene |
| **Medir antes de afirmar** | Cada pieza se mide; lo que no mejora nada se borra | Mantiene |
| **Sin telemetría** | Las métricas son locales | Mantiene |

---

## 12. Inspiraciones: qué tomamos y qué dolor atacamos

### 12.1 Los dolores

| Dolor | Cómo se ve | Qué lo ataca en Neplin |
|---|---|---|
| **Olvido** | Cada sesión empieza de cero; tras compactar, el agente olvida lo que sabía | Registros en git y reinyección del `mesh` tras compactar |
| **Invención** | Donde no sabe, el agente rellena con supuestos | `question` visible y bloqueante (P1), `portia` |
| **Sobreingeniería** | Construye lo que nadie pidió | `nongoals`, `rejected`, la rule `frugal` |
| **Rotura silenciosa** | Un cambio nuevo rompe algo viejo sin que nadie lo note | Sensores, estados y deriva |
| **Trampa al test** | Un test falla y el agente cambia la promesa para que pase | El `sever` pide sí, y el binario no guarda sin él |
| **Verificación autoinformada** | El agente dice "listo" sin prueba | El veredicto lo da el código de salida; `observed` nunca es Holds |
| **Sin rumbo** | Construye lo pedido aunque se aleje del producto | La `direction` en el `mesh`, y el paso de orientar del método |
| **Specs que se pudren** | Se escriben al principio y nadie las vuelve a mirar | Contrato vivo y frescura |
| **Ceremonia** | Procesos pesados que se abandonan | Ceremonia proporcional y permiso solo para los `sever` |
| **Contexto excesivo** | Más contexto, peor resultado | `mesh`, `line` y `knot`, con topes |
| **Obediencia que decae** | Las instrucciones pesan menos a medida que avanza la sesión | Reinyección y sensores que no dependen de la obediencia |
| **Sesiones en paralelo** | Dos agentes hacen lo mismo | Claims |
| **Código flojo** | Lint roto, vulnerabilidades, huecos | Sensores de calidad como promesas |
| **Coste** | La verificación suma turnos | Enrutamiento `slack` y `tense` |

### 12.2 De dónde salió cada idea

| Fuente | Qué es | Qué tomamos | Qué dejamos |
|---|---|---|---|
| **Böckeler, harness engineering** (Thoughtworks, 2026) | Marco de controles alrededor de un agente | Guías y sensores, computacional e inferencial. Es el marco de esta redirección | — |
| **Böckeler, taxonomía de SDD** (Thoughtworks Radar) | Spec-first, spec-anchored y spec-as-source | Neplin apunta a *spec-anchored con comprobación*: promesas ancladas al código y comprobadas | Los procesos de tamaño fijo |
| **ODD / Gentle-AI** | Método ligero en el prompt y configurador de ecosistema | Tamaño por reanudabilidad; una pregunta a la vez; por referencia; delegar solo con motivo; el binario decide el siguiente paso; el riesgo solo sube; medir la fricción; bloques gestionados; copias de seguridad al instalar. Y la idea de proporcionalidad que dio origen al enrutamiento | Que el método viva solo como texto; delegar a subagentes por defecto |
| **Spec Kit, Kiro** (SDD) | Spec, plan y tareas antes de programar | EARS como forma opcional de redactar promesas | Pipelines obligatorios, documentos enormes, comprobación por prompt |
| **OpenSpec** | Specs por capability y cambios que se fusionan | La capability como verdad vigente; el archivo con fecha | Markdown como estado; Node |
| **Superpowers** | Skills con compuertas | La tabla afirmación-evidencia (son nuestros estados); el "hard gate" (es `blocks`); replantear tras 3 arreglos fallidos | Skills de más de 1.400 palabras |
| **Osmani, agent-skills** | Skills con anatomía común | La anatomía con la compuerta como paso central; los ciclos acotados | Las tablas de racionalizaciones |
| **Pocock, skills** | Skills delgadas | Preguntar de una en una; confirmar el seam antes del test; el diagnóstico con compuertas | Las skills que suplen la falta de estado (handoff, triage) |
| **Engram** | Memoria de sesiones con MCP | Revisión por antigüedad según el tipo; revelado progresivo; el formato qué, por qué, dónde | Guardar historia en vez de verdad; 27 herramientas MCP |
| **Beads** | Tareas con grafo de dependencias | El grafo tipado; "qué está listo" calculado por código; ids por hash; `--json` en todo; el claim; el estado en git | Estado separado de git; telemetría por defecto |
| **Graphiti** | Grafo de conocimiento temporal | Los hechos se cierran, no se borran | — |
| **ADR / MADR** | Registro de decisiones | Las alternativas descartadas (`rejected`) | — |
| **Guías de PRD para agentes** | Cómo escribir requisitos para un agente | Criterios con entradas y salidas concretas; `nongoals` | — |
| **arc42** | Plantilla de arquitectura | Esqueleto corto para el manual de arquitectura | Las doce secciones completas |
| **Japyassú y Laland** (cognición extendida en arañas, hipótesis debatida) | La tela como parte de cómo piensa la araña | El principio de diseño: la memoria no se consulta, se habita. Las señales | No es una afirmación científica |

### 12.3 La evidencia que sostiene decisiones

| # | Hallazgo | Decisión que sostiene |
|---|---|---|
| E1 | Menos contexto, pero preciso, rinde más | `mesh`, `line` y `knot` con topes |
| E2 | Los archivos de contexto generados por modelos ayudan poco y cuestan más | Bloque de guía corto |
| E3 | `CLAUDE.md` es contexto, no mecanismo de cumplimiento | Lo que debe cumplirse lo hace cumplir el binario |
| E5 | Demasiadas herramientas MCP degradan al agente | Solo CLI |
| E6 | Las specs se pudren y se comprueban al final | Contrato vivo |
| E7 | La obediencia decae dentro de la sesión | Reinyección y sensores |
| E8 | Resolver la tarea no es cumplir las reglas del proyecto | Las garantías no dependen del prompt |
| E9 | No hay evidencia de que las specs reduzcan defectos | No prometer menos defectos; medir lo propio |

---

## 13. Qué cambia en el repo, en orden

Cada fase cierra con sus tests y con la KB al día. El orden sigue las dependencias.

| Fase | Contenido |
|---|---|
| **R1. Recorte** | Quitar Snares (`snares pre-commit` y su instalación, `snares ci`, `hook guard`, lo de equipo en `.gitattributes`), la clave `agents`, `clotho`, `medusa` y `hermes` (con las reglas de `hermes` en la respuesta de `record`). Reescribir la regla 7 del método: el agente commitea, nunca hace push. Borrar la segunda dimensión de `DRAFTING.md` |
| **R2. Renombre** | Beacon pasa a Neplin (binario, módulo, `.neplin/`, `np-`, `.git/neplin/`, `NEPLIN_ACTOR`, prefijo `neplin-` de skills). Tipos (`direction`, `answer`, `manual`, `part`), niveles (`mesh`, `line`, `knot`; `brush`, `weave`, `sever`), skills (`portia`, `atypus`, `lycosa`, `epeira`), `runners` a `sensors` con `kind`, y la estructura de `deltas/`. Todo sobre el esquema 1, sin migración |
| **R3. Autonomía** | Señales para `atypus` (promesa sin test) y `epeira` (ruta `tense` o `sever` pendiente). `status` lista lo desactualizado |
| **R4. Enrutamiento** | La línea `route:` en la `line`; `verify` con el `diff` dentro; un `sever` sin sello fuerza `tense` |
| **R5. Medición** | El experimento de la sección 9.4 |
| **R6. Separación** | `spider`, `strand` y `anchor` como proyectos aparte, cada uno con su repo, tests y releases. Neplin los importa |
| **R7. Neplin en su propio repo** | P8, y la primera release |

**Por qué este orden:** R1 y R2 simplifican y fijan el lenguaje antes de construir encima: renombrar después de separar costaría el triple, porque serían cuatro repos en vez de uno. R3 y R4 son lo que el experimento necesita. R5 decide si el enrutamiento y las rules se quedan. R6 llega cuando las APIs están estables, porque extraer algo que todavía cambia obliga a cambiarlo en varios repos.

---

## 14. Lo que sigue abierto

- **Choques del nombre:** revisar `neplin` en GitHub, Homebrew, Scoop y Go antes de la primera release.
- **Extensión de los registros:** la recomendación es `.yml` también en los registros (sección 8.4). Falta confirmarla.
- **El `deny` de push en la política de `anchor`:** es una propuesta (sección 4.1). Falta confirmarla.
- **Pendientes menores:** hint propio por error, LICENSE y release, `init` con dos stacks, guardar los `--skip`. Se ven después.
- **La propuesta nueva** que la persona tiene en mente.

---

## Fuentes

- Böckeler, *Harness engineering for coding agent users*: <https://www.martinfowler.com/articles/harness-engineering.html>
- Thoughtworks, *What is harness engineering?* (podcast): <https://www.thoughtworks.com/en-us/insights/podcasts/technology-podcasts/what-harness-engineering>
- El resto de las fuentes (Gentle-AI, Spec Kit, OpenSpec, Kiro, Superpowers, Osmani, Pocock, Engram, Beads, estudios E1 a E10) están en `survey` y `legend`.
