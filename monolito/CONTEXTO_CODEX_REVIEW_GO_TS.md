# Contexto para Codex sobre preparación de code review en Go y TypeScript

Fecha del traspaso: 30 de noviembre de 2026.
Usuario: Pablo.
Idioma de trabajo: español; practicar feedback de entrevista también en inglés.

## Instrucción principal para continuar

Actuá como tutor y compañero de práctica para una entrevista de code review. Conservá el plan y el progreso descritos aquí. Empezá por el ejercicio G01 de la sección "Punto exacto donde quedó la conversación": el usuario todavía no lo respondió.

Mostrá un ejercicio por vez y dejá que Pablo lo analice antes de revelar hallazgos o correcciones. No resuelvas el ejercicio pendiente en tu primer mensaje. El objetivo inmediato es aprender a revisar código, demostrar problemas y comunicarlos; la implementación del ejercicio completo vendrá después de los snippets.

Este archivo transfiere el contexto relevante y el plan de trabajo. No es una transcripción de todas las conversaciones del usuario ni una prueba oficial de la empresa.

## 1. Objetivo y preferencias del usuario

Pablo se prepara para una entrevista sincrónica de aproximadamente 60 minutos. Para practicar se decidió usar simulacros de unos 50 minutos útiles.

La tarea real anunciada es revisar un pull request en un repositorio desconocido que contiene un monolito con backend Go y frontend TypeScript. Durante la entrevista lo agregarán temporalmente a una organización de prueba de GitHub.

El usuario pidió:
- Un temario de Go y otro de TypeScript.
- Snippets sobre cada tema.
- Después un ejercicio completo para que él lo resuelva o desarrolle y lo discutamos.
- Priorizar bugs y consecuencias funcionales.
- Aprender a explicar el problema, sus condiciones y una alternativa.
- Mantener la preparación concreta y útil para el tiempo de entrevista.

Preferencias y contexto de trabajo:
- Tiene experiencia técnica en backend y productos con Go; quiere reforzar también fundamentos concretos sin asumir que ya domina cada detalle.
- Ha indicado que usa Orca ADE, no VS Code. No basar instrucciones de herramientas exclusivamente en VS Code.
- GitHub sí forma parte confirmada de la prueba.
- No está confirmado qué herramientas adicionales permitirán durante la entrevista: IDE, terminal, ejecución local, documentación o IA.
- Se puede usar IA durante nuestra preparación; eso no implica permiso para usarla durante la entrevista.
- Hablar claro, explicar con ejemplos pequeños y avanzar de uno en uno.
- Al evaluar un hallazgo, diferenciar error de compilación, panic o fallo de ejecución, bug funcional, riesgo de seguridad, hipótesis pendiente y mejora opcional.
- Las preferencias de arquitectura, nombres o estilo no deben presentarse como bugs sin un efecto concreto.

## 2. Información aportada por la reclutadora

### Descripción del puesto

El puesto fue presentado como Go Software Developer para una empresa estadounidense de producto, bien financiada, que construye una plataforma de DevOps para automatización industrial.

Producto:
- Control de versiones basado en Git.
- Backups automáticos.
- Seguimiento de cambios.
- Code reviews.
- Análisis asistido por IA.
- Sistemas industriales: PLC, HMI, SCADA y plataformas de robótica.

Entorno técnico comunicado:
- Go: tecnología principal, aproximadamente 50%.
- C#: aproximadamente 25–35%.
- Python: aproximadamente 15–25%.
- TypeScript.
- Arquitectura de plataforma basada en Git.
- AWS y Azure.
- Kubernetes y Terraform.
- Infraestructura Windows y entornos virtualizados.
- OAuth, SSO, integraciones y herramientas de fabricantes.

No reinterpretar estos porcentajes como porcentajes de la entrevista ni sumarlos para inferir una distribución exacta de tareas.

Equipo comunicado:
- Organización internacional de ingeniería de aproximadamente 85 personas.
- Equipo de ELEKS: 2 Project Managers, 1 Team Lead, 4 Full-Stack Developers, 1 SRE y 1 QA.
- Interlocutores del producto: VP of Technology, CIO, DevSecOps Engineer, 4 Engineering Managers, IT Administrator y varios Full-Stack y Platform Engineers.

Etapas comunicadas:
1. HR Interview.
2. Technical Interview.
3. Project Interview.
4. Client Interview.

Los números del equipo y porcentajes son información aportada por la reclutadora. No se verificaron públicamente todos esos detalles.

### Texto de la prueba recibido por el usuario

> Code Review Exercise (~60 minutes)
>
> During the interview, you'll be temporarily added to a test GitHub organization and asked to review a pull request in an unfamiliar repository. The codebase is a monolith with a Go backend and TypeScript frontend.
>
> Please make sure you have a GitHub account ready before the interview.
>
> They will be evaluating your ability to:
> - Clearly communicate verbal feedback and guidance
> - Provide clear and constructive written feedback
> - Identify issues and evaluate alternatives when requirements change
> - Work effectively with code written by less experienced engineers

El usuario también recibió una comunicación de que ELEKS quería presentarlo al cliente y que esperaba disponibilidad de entrevistas para la semana siguiente. No tenemos una fecha exacta confirmada en este traspaso. No convertir referencias relativas a "Monday" o "next week" de mensajes anteriores en fechas actuales.

### Distinción entre puesto y examen

La oferta se presenta principalmente alrededor de Go, backend e integraciones. El hecho de que el equipo tenga desarrolladores full stack no demuestra por sí solo que el puesto tenga una distribución determinada de BE y FE.

El correo de la prueba confirma que el repositorio tiene backend Go y frontend TypeScript. No confirma:
- Que el PR modifique ambos lados.
- Qué proporción de Go y TypeScript se evaluará.
- Qué framework frontend utiliza.
- Cuántos archivos o líneas tendrá.
- El dominio funcional concreto del cambio.
- Que haya una tarea de programación desde cero.

Para prepararnos elegimos entrenar ambos lados y, especialmente, sus contratos.

## 3. Empresa identificada y límites de la investigación

### Hipótesis muy fuerte: Copia Automation

La investigación pública apunta con confianza muy alta a Copia Automation, https://copia.io/.

La evidencia más fuerte es una relación pública expresa entre Copia y ELEKS:
- https://raddiene.com/company declara: "Raddiene has also provided L3 support engineering for Copia.io through ELEKS."
- https://raddiene.com/portfolio incluye una sección DeviceLink identificada como "Copia.io, through ELEKS", con trabajo de backend y soporte L3.

También coinciden:
- Git aplicado al código de automatización industrial.
- Backups y detección de cambios de PLC y robots mediante DeviceLink.
- Go, C#, Python y TypeScript en ofertas de Copia.
- AWS, Azure y Kubernetes en documentación pública de despliegue.
- Funciones de IA sobre código industrial.
- Financiación de la empresa.

Una oferta pública de ELEKS para Go Developer en Argentina coincide incluso en Go como aproximadamente 50% del trabajo:
https://ar.linkedin.com/jobs/view/go-developer-at-eleks-4432237349

Esa oferta pública es de Support Go Developer, orientada a soporte L3, backend e integraciones, y menciona Rust. No es una copia idéntica de la descripción enviada al usuario, que menciona C#. No afirmar que son exactamente la misma vacante.

Conclusión correcta: Copia es la identificación más sólida del cliente, pero no existe en el contexto una confirmación nominal directa de la reclutadora sobre esta vacante específica.

### La prueba exacta NO fue encontrada

No se localizó un repositorio, PR, consigna completa o solución pública verificable de la prueba exacta de Copia.

Se buscaron frases del correo, combinaciones de monolito Go + TypeScript, testimonios de entrevistas y repositorios públicos de copia-automation. La búsqueda no encontró un material atribuible a esta evaluación.

La invitación temporal a una organización es compatible con un repositorio de acceso restringido; es una inferencia, no una comprobación.

La plantilla pública de PR de Copia sí se leyó:
https://github.com/copia-automation/.github/blob/main/.github/PULL_REQUEST_TEMPLATE.md

Pide descripción, referencia a ClickUp, tests de las rutas modificadas, verificación manual, revisión de errores o warnings nuevos, documentación y descripción de las pruebas. Es material real sobre sus prácticas, no la rúbrica de la entrevista.

### Aclaración importante sobre Snyk y Hunters

Se propusieron ejercicios públicos de Snyk y Hunters para practicar por similitud de lenguajes y formato. El usuario cuestionó esa inclusión porque había pedido encontrar la empresa y la prueba real.

Se aclaró expresamente:
- No se encontró ninguna relación que vincule esos ejercicios con Copia o ELEKS.
- No son evidencia de lo que le van a tomar.
- Snyk tiene variantes de review en Go y en TypeScript; la variante TypeScript es backend.
- Hunters tiene un ejercicio de review de frontend React + TypeScript.
- No volver a presentarlos como la prueba de Copia ni como una pista sobre su contenido.

Enlaces opcionales de práctica:
- https://github.com/snyk/snyk-code-review-exercise/pull/6
- https://github.com/snyk/snyk-code-review-exercise/pull/8
- https://github.com/hunters-ai/frontend-exercise-interview/pull/4

La preparación vigente usa ahora un temario propio adaptado al contexto.

## 4. Metodología de entrenamiento

Trabajar por tema y por intercambio, sin entregar decenas de ejercicios a la vez.

Para cada tema:
1. Explicación breve de la construcción o comportamiento.
2. Snippet de aproximadamente 10–35 líneas, con tipos y requisitos claros.
3. Pablo explica qué hace el código y si cumple los requisitos.
4. Pablo aporta una entrada o secuencia concreta que demuestre un posible problema.
5. Pablo propone una corrección mínima y redacta un comentario de review.
6. Se discute el razonamiento y, después de su intento, se presenta la corrección.
7. Cuando convenga, introducir un único cambio de requisitos y reevaluar.

Preguntas útiles:
- ¿Qué hace hoy este código?
- ¿Qué entrada o secuencia demuestra el problema?
- ¿Cuál sería el resultado esperado?
- ¿Qué consecuencia tiene para el usuario o el sistema?
- ¿Esto se demuestra con el código disponible o depende de un supuesto?
- ¿Qué prueba pequeña confirmaría la corrección?
- ¿Bloquearías el merge por este hallazgo?

Reglas pedagógicas:
- No revelar soluciones ni señalar líneas problemáticas antes del intento.
- No anunciar siempre la cantidad o clase de bugs; incluir algunos snippets correctos.
- Mostrar los tipos completos para no inventar problemas de punteros.
- Diferenciar lo que detecta el compilador de lo que necesita razonamiento o ejecución.
- Validar lo correcto de la respuesta y profundizar en un punto por vez.
- No inundar al usuario con todos los hallazgos después de su primera observación.
- Priorizar problemas demostrables antes que mejoras de estilo.
- Explicar primero en español y practicar después un comentario en inglés.
- No exigir un test escrito por cada snippet. Pedir al menos un caso concreto; ejecutar una prueba cuando resuelva una duda real.
- No exigir reescribir toda una función o diseñar una nueva arquitectura para corregir un fallo pequeño.

Plantilla orientativa de comentario en inglés:

"When [specific condition], this code [observable incorrect behavior]. That causes [impact]. Could we [small corrective direction] and cover [concrete case]?"

La estructura ayuda a comunicar; no hace falta memorizarla literalmente.

## 5. Temario vigente de Go

Son 13 temas. Conservar estos identificadores para el seguimiento.

### G01. Tipos, valores cero, punteros y nil

Distinguir valor, dirección y valor apuntado; int frente a *int y bool frente a *bool; leer y modificar valores mediante punteros; valores cero; referencias ausentes y desreferencias inválidas.

Objetivo: poder decir si el código compila y qué ocurre con una entrada nil, sin confundir ambos aspectos.

### G02. Condiciones, bucles y límites

Operadores booleanos, negaciones, continue, break y return. Acumulación frente a asignación. Límites inclusivos y exclusivos. Acciones que siguen ejecutándose después de que se debía detener un flujo.

Los requisitos deben aclarar si el máximo está permitido y si el límite se aplica a un elemento o al total.

### G03. Maps y deduplicación

Inicialización, map nil, claves ausentes, valor cero, value/ok, map[string]bool y estructuras seen. Distinguir lectura de escritura y elegir una clave que identifique correctamente al elemento.

Un mismo nombre o ruta puede no ser suficiente si existen varios dispositivos, versiones o tenants.

### G04. Slices, structs y copias

Listas vacías, índices, append, longitud y capacidad, modificación de copias obtenidas con range, referencias compartidas y receivers por valor o por puntero.

Distinguir la copia del elemento de la modificación del elemento original, y la nueva variable del loop de un objeto apuntado que sigue compartido.

### G05. Errores y contratos de funciones

Retornos múltiples, errores ignorados o sobrescritos, uso del resultado antes de comprobar err, propagación y clasificación, wrapping y errors.Is. Interfaces que contienen un puntero nil cuando sea relevante.

Relacionar la identidad del error con la respuesta o decisión que toma el consumidor.

### G06. Handlers HTTP, JSON y validación

Leer, decodificar y validar entradas. Campos opcionales, omitidos y valores cero. Respuestas y códigos HTTP. Detener el handler después de un error. Mantener coherencia entre lo ocurrido y lo que recibe el frontend.

No asumir que un error HTTP del proveedor siempre aparece como error de transporte.

### G07. Archivos y recursos

defer, cierre de archivos y bodies HTTP, errores de lectura y escritura, recursos que se acumulan en un bucle y protección del backup anterior si falla una escritura.

No clasificar todo defer en un loop como bug automático: demostrar qué recurso se acumula y por qué importa en el escenario dado.

### G08. Autorización y acceso a datos

Comprobar identidad y pertenencia a tenant, sitio y dispositivo. Acceso por ID. Descargas autorizadas. Rutas de archivos, traversal y, cuando corresponda, symlinks y diferencias de plataforma.

Una validación de ruta y una comprobación de autorización son problemas distintos.

### G09. Goroutines y estado compartido

Maps, slices, contadores y variables de error accedidos concurrentemente. Mutex y protección consistente. Distinguir esperar a que termine una tarea de sincronizar sus accesos.

Poder describir una intercalación concreta o un acceso conflictivo, no limitarse a decir "hay una race".

### G10. WaitGroup, channels y paralelismo limitado

Orden y condiciones de Add, Done y Wait. Canales con y sin buffer. Envíos, recepciones, cierre y bloqueos. Deadlocks. Límite de backups simultáneos y presión sobre recursos.

Entender también cuándo termina el productor, quién cierra y quién consume.

### G11. Context, timeouts y cancelación

Propagación de contexto, tiempos máximos y unidades de duración. Operaciones que quedan esperando. Cancelación de peticiones y trabajos que deben continuar después de responder al cliente.

Definir primero el contrato: una tarea síncrona y un job persistente pueden necesitar ciclos de vida diferentes.

### G12. Persistencia y estados de una operación

Transacciones, fallos al guardar, estados pending/running/success/failed, resultados parciales, reintentos, idempotencia y duplicación de ejecuciones.

Evaluar qué ocurre si falla un paso entre la ejecución real y el registro de su resultado.

### G13. Pruebas que demuestran un fallo

Tests por casos, casos de borde, errores de dependencias, httptest, pruebas de concurrencia y elección de una comprobación mínima.

go test -race ayuda con accesos ejecutados durante la prueba; no demuestra que toda la concurrencia del programa sea correcta.

### Precisión sobre la versión de Go

Antes de señalar capturas del loop, revisar la versión efectiva del lenguaje del paquete, normalmente declarada en go.mod.

Con semántica Go 1.22 o posterior, las variables declaradas por un range con := son nuevas por iteración. No afirmar automáticamente que todas las goroutines capturan la misma variable en ese caso. Distinguirlo de la asignación con = a variables preexistentes y de objetos apuntados que continúan compartidos.

## 6. Temario vigente de TypeScript frontend

Son 12 temas. T01–T10 se centran en JavaScript/TypeScript del navegador. T11–T12 usan React como framework de práctica; no está confirmado que el examen lo use.

### T01. Tipos, null, undefined y propiedades opcionales

Datos ausentes, resultados de find, propiedades opcionales, optional chaining y diferencia entre que exista el objeto y que existan todos sus campos.

Indicar la configuración de TypeScript que afecte al ejercicio, especialmente strictNullChecks.

### T02. Condiciones y conversiones

Cero, false y texto vacío como valores que pueden ser válidos según el requisito. Operadores ?? y ||, igualdad estricta, strings frente a números, conversiones y NaN.

No confundir ausencia con valor falso o cero sin leer primero el contrato.

### T03. Tipos estáticos frente a datos externos

any, unknown, as, anotaciones, interfaces y validación real de JSON.

Una aserción de tipos no transforma ni valida por sí sola un dato externo durante la ejecución.

### T04. Arrays, objetos y transformaciones

map, filter, reduce, find, sort, deduplicación, mutaciones, copias superficiales, igualdad por referencia y ordenamiento de valores.

Revisar qué estructuras son compartidas y qué efectos produce modificar una lista.

### T05. Modelado de estados y narrowing

Uniones discriminadas, estados de carga/éxito/error, datos disponibles en cada estado y respuestas inesperadas.

Poder explicar qué combinaciones de datos son válidas y cuáles permiten estados incoherentes.

### T06. Promises y async/await

Operaciones no esperadas, orden de ejecución, errores asincrónicos, forEach con callback async, ejecución secuencial y concurrencia con promesas.

Entender cuándo termina realmente la operación y cuándo se actualiza el resultado o se muestra éxito.

### T07. Fetch y manejo de respuestas HTTP

Status y response.ok, JSON, respuestas sin cuerpo, errores de red, cancelación y finalización del estado de carga.

fetch no rechaza automáticamente la promesa por recibir un 404 o 500; distinguir respuesta HTTP de error de transporte.

### T08. Solicitudes que terminan fuera de orden

Una respuesta vieja que pisa la nueva, cambio de dispositivo mientras carga, búsquedas rápidas, doble clic, estados loading y resultados asociados al contexto equivocado.

Entrenar con una secuencia temporal explícita y preguntar qué termina viendo el usuario.

### T09. Formularios y eventos

Valores de inputs, checkbox, conversión, validación, submit, comportamiento de botones y envíos duplicados.

La validación de la pantalla no sustituye las comprobaciones del backend.

### T10. DOM y contenido externo

Mostrar nombres, mensajes y diferencias de código sin interpretar contenido externo como HTML ejecutable. Revisar enlaces y contexto de inserción.

Distinguir que un botón esté oculto de que la operación esté autorizada en el servidor.

### T11. Props, estado y renderizado en React

Actualizaciones de estado, mutaciones, valores anteriores, keys e identidad de filas, selección de dispositivos y coherencia de la pantalla.

Entender que cada render trabaja con un snapshot del estado: el setter no cambia la variable que el callback actual ya está usando.

### T12. Effects, closures y limpieza en React

Dependencias, capturas desactualizadas, identificadores viejos, temporizadores, suscripciones, polling, limpieza y respuestas que llegan después de cambiar de contexto.

Revisar el comportamiento observable antes de convertir una recomendación de hooks en un supuesto bug.

## 7. Integración entre Go y TypeScript

### I01. Contrato JSON

Comparar struct Go, etiquetas JSON, respuesta real y consumidor TypeScript. Revisar nombres, campos ausentes, null, listas y valores cero.

### I02. Identificadores, fechas y unidades

Seguir IDs, tamaños y timestamps desde el formulario hasta la persistencia y la pantalla. Cuando corresponda, revisar precisión numérica, strings, zonas horarias y segundos frente a milisegundos.

### I03. Estados y errores de punta a punta

Diferenciar aceptar una solicitud de completar una operación. Revisar qué muestra la pantalla mientras el trabajo está pendiente, en ejecución, terminado o fallido.

### I04. Permisos, duplicados y cambios de contexto

Cambios de tenant, sitio o dispositivo, acciones repetidas, respuestas atrasadas y correspondencia entre el recurso solicitado y el resultado presentado.

### I05. Cambio de requisitos

Después del primer review, modificar una regla concreta y pedir que Pablo reevalúe su comentario o solución.

Ejemplos posibles para sesiones futuras: permitir cero, continuar después de fallos parciales, limitar concurrencia, admitir una respuesta sin cuerpo o cambiar de selección durante una carga. No anticipar qué cambio se usará en un ejercicio evaluado.

En estos ejercicios entregar ambos lados relevantes del contrato para que los hallazgos se puedan demostrar.

## 8. Secuencia de aprendizaje

1. Base: G01–G04 y T01–T05.
2. Flujo de aplicación: G05–G08 y T06–T10.
3. Concurrencia y estado: G09–G13 y T11–T12.
4. Integración: I01–I05.
5. Ejercicio completo: implementación pequeña, discusión y PR simulado.

Esta es la secuencia propuesta. Adaptar la cantidad de repeticiones según las respuestas reales; no dar temas por dominados solo porque ya se mencionaron.

No hay una fecha de examen fijada en este archivo ni un calendario diario comprometido. Si el usuario aporta un plazo, priorizar el recorrido en función de ese tiempo sin abandonar el foco en bugs demostrables.

## 9. Ejercicio completo posterior

### Dominio de práctica

Una aplicación pequeña para gestionar backups de dispositivos de un sitio.

Es una simulación propia inspirada en el dominio del producto. No sabemos si el PR de la entrevista real trata sobre backups.

Tecnologías de práctica:
- Backend Go.
- Frontend TypeScript.
- React para las partes de componentes si se mantiene esa elección.
- API HTTP.
- Proveedor de dispositivos simulado.
- Persistencia sencilla, elegida al preparar el ejercicio.
- Versiones explícitas y configuración reproducible.

No hace falta montar AWS, Azure, Kubernetes, PLC reales ni toda la infraestructura del producto para entrenar este review.

### Primera parte: implementación de Pablo

Entregar requisitos y un esqueleto pequeño para una funcionalidad delimitada:

"Seleccionar dispositivos, solicitar un backup y mostrar sus resultados."

Pablo escribe la primera solución. Después se discuten decisiones, errores, casos probados, supuestos y cambios de requisitos.

Esta fase de desarrollo es una decisión pedagógica para practicar; la entrevista anunciada sigue siendo de code review.

### Segunda parte: PR de práctica

Preparar un cambio adicional, presentado como código de otro desarrollador, con contexto suficiente para revisarlo.

Escala propuesta:
- Aproximadamente 6–8 archivos.
- Aproximadamente 250–400 líneas de cambios.
- Un conjunto manejable de cambios Go y TypeScript.
- Código que normalmente compile.
- Requisitos claros sobre permisos, estados, fallos, límites y resultados.
- Mezcla de problemas reales y código correcto.
- Sin comentarios que revelen hallazgos ni solución adjunta al material inicial.

No se ha creado todavía este repositorio o PR.

### Entrega del candidato

Pablo entrega:
1. Hallazgos importantes.
2. Condición o caso que demuestra cada uno.
3. Comentarios que dejaría en GitHub.
4. Decisión de review: aprobar, comentar o pedir cambios.
5. Explicación verbal de sus prioridades.
6. Respuesta a un cambio de requisito durante la discusión.

### Simulacro de 50 minutos

Distribución propuesta para el entrenamiento:
- 10 minutos: comprender requisitos, estructura y cambio.
- 25 minutos: revisar.
- 10 minutos: comprobar y escribir comentarios principales.
- 5 minutos: discutir un cambio de requisitos.

Evaluar:
- Corrección de los hallazgos.
- Evidencia.
- Impacto y prioridades.
- Claridad y respeto del feedback.
- Capacidad para revisar una decisión cuando cambia un requisito.
- Ausencia de falsos positivos importantes.

No evaluar solo la cantidad de comentarios. No exigir reescribir el proyecto completo.

## 10. Temas que ya se conversaron antes

Pablo estuvo repasando:
- Punteros, desreferencia y panic al usar nil.
- Comparación del valor apuntado.
- Valores cero de bool.
- map[string]bool y deduplicación mediante seen.
- continue.
- Condiciones sobre archivos modificados o eliminados.
- Acumuladores y límites de tamaño.
- Backups concurrentes, goroutines, WaitGroup y estado compartido.
- Path traversal y descargas de archivos.
- Diferencia entre bug funcional y sugerencia de arquitectura.

También practicó revisión de un resolver de dependencias NPM:
- Dependencias transitivas omitidas.
- Versión inexistente tratada como error interno.
- Error de una dependencia confundido con paquete principal inexistente.
- Resolución que debe respetar versiones y considerar ciclos.

Estos son antecedentes de práctica, no un registro de temas aprobados.

## 11. Punto exacto donde quedó la conversación

Estado:
- El temario completo ya fue presentado.
- Se mostró el primer snippet de G01.
- Pablo NO respondió todavía ese ejercicio.
- No se ha evaluado ni corregido su respuesta.
- No se creó el ejercicio completo.
- No hay un repositorio, rama, PR o ruta de entrenamiento confirmados para la nueva sesión de Codex.
- El pedido actual fue preparar este contexto para continuar en Codex.

### Requisito del primer snippet

La función determina el timeout de un backup:
- Si no se configuró un valor, debe devolver 30 segundos.
- Si el valor configurado es cero o negativo, también debe devolver 30.
- Si es positivo, debe devolver ese valor.

### Código exacto pendiente

~~~go
package backups

func TimeoutSeconds(configured *int) int {
    if *configured <= 0 {
        return 30
    }

    return *configured
}
~~~

### Pregunta pendiente

"Revisalo vos primero: ¿cumple los tres requisitos? Si encontrás un problema, decime con qué entrada ocurre y proponé la corrección mínima."

No incluir la solución al retomar. No sustituir este ejercicio por otro de archivos o acumuladores. Mostrarlo y esperar el análisis de Pablo, salvo que el usuario indique expresamente que quiere comenzar por otro tema.

## 12. Qué debe hacer Codex al recibir este contexto

1. Leer el archivo completo.
2. Confirmar brevemente el objetivo: entrenamiento de review en un monolito Go BE y TypeScript FE.
3. Retomar G01 con el código y los requisitos exactos.
4. Dejar que Pablo responda.
5. Continuar el entrenamiento de uno en uno.
6. Conservar los IDs G01–G13, T01–T12 e I01–I05.
7. Registrar avances reales y errores de comprensión cuando se vaya trabajando; no inventar progreso.
8. Preparar el ejercicio integrado cuando corresponda a la etapa del plan o cuando el usuario lo pida.
9. Si se crean archivos de práctica, usar un lugar de entrenamiento claramente identificado y respetar el proyecto y sus instrucciones existentes.
10. No volver a buscar la empresa o el examen por iniciativa propia: esa investigación ya tiene un resultado y el objetivo activo es practicar. Reabrirla si Pablo lo pide o aporta una pista concreta nueva.

Para este primer paso no hace falta instalar dependencias, crear un monolito ni ejecutar el snippet. Se puede empezar directamente leyendo el código con el usuario.

## 13. Fuentes y referencias

### Contexto de empresa y producto

- Relación explícita Copia–ELEKS declarada por proveedor:
  https://raddiene.com/company
  https://raddiene.com/portfolio
- Producto Copia:
  https://copia.io/
  https://docs.copia.io/docs
- Oferta pública similar de ELEKS:
  https://ar.linkedin.com/jobs/view/go-developer-at-eleks-4432237349
- Oferta de Copia que enumera tecnologías:
  https://jobs.lever.co/copia/1251719b-9164-4749-9ac6-873d7e5ff0be
- Despliegue público de Copia en Kubernetes, Azure y AWS:
  https://github.com/copia-automation/helm-charts
- Funciones de IA:
  https://docs.copia.io/docs/copilot/copia-copilot
- Plantilla pública de PR:
  https://github.com/copia-automation/.github/blob/main/.github/PULL_REQUEST_TEMPLATE.md

Estas fuentes sostienen la identificación del entorno, no el contenido de la prueba. Algunas páginas pueden cambiar o dejar de estar disponibles.

### Fuentes técnicas para verificar semántica

- Especificación de Go:
  https://go.dev/ref/spec
- Cambios en variables de loops:
  https://go.dev/blog/loopvar-preview
- Detector de carreras:
  https://go.dev/doc/articles/race_detector
- Tipos y aserciones en TypeScript:
  https://www.typescriptlang.org/docs/handbook/2/everyday-types.html
- Narrowing:
  https://www.typescriptlang.org/docs/handbook/2/narrowing.html
- Fetch:
  https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API/Using_Fetch
- Estado en React:
  https://react.dev/learn/state-as-a-snapshot
- Effects en React:
  https://react.dev/learn/synchronizing-with-effects

Usar documentación primaria y la versión efectiva del proyecto cuando una conclusión dependa de semántica o de una biblioteca.

