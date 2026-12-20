// Package recetas define el formato de las recetas de marca y su intérprete.
//
// Una receta describe, solo con datos, cómo reconocer el panel web de una marca de antena,
// cómo entrar, cómo saber su rol (estación o punto de acceso) y cómo leer la señal en dBm.
// El intérprete solo hace peticiones HTTP a la IP de la antena y extrae texto: nunca ejecuta
// código ni habla con otros equipos, aunque la receta lo pida.
package recetas

// FormatoActual es la versión del formato que entiende este núcleo.
// Formato 2 añade: «calcular» (md5, base64…), extractores «cookie» y «url», y regex en
// «exigir» y «errores». Las recetas que lo usen deben declarar "formato": 2. Las recetas con un
// formato mayor se ignoran (vienen de un catálogo más nuevo que la app).
const FormatoActual = 2

// Catalogo es el conjunto de recetas que usa la app.
type Catalogo struct {
	Formato int      `json:"formato"`
	Version int      `json:"version"`
	Fecha   string   `json:"fecha"` // AAAA-MM-DD
	Marcas  []Receta `json:"marcas"`
}

// Receta describe una marca/familia de firmware. El orden de las recetas en el catálogo
// es su prioridad al reconocer un panel.
type Receta struct {
	ID         string  `json:"id"`
	Nombre     string  `json:"nombre"`
	Verificada bool    `json:"verificada"` // probada con equipo real
	Modelos    string  `json:"modelos"`
	Formato    int     `json:"formato,omitempty"` // 0 = el del catálogo
	Fabrica    Fabrica `json:"fabrica"`

	Huella []ReglaHuella `json:"huella"`

	// Esquemas a probar al entrar, en orden (por defecto https y luego http).
	Esquemas []string      `json:"esquemas,omitempty"`
	Entrar   []Alternativa `json:"entrar,omitempty"`
	Rol      *ConsultaRol  `json:"rol,omitempty"`
	Leer     *Lectura      `json:"leer,omitempty"`

	// Si es true, al escanear se entra con las credenciales de fábrica para saber el rol y
	// la señal (como el prototipo con Todaair). Solo para marcas donde es inocuo.
	RolAlEscanear bool `json:"rol_al_escanear,omitempty"`

	// Motor: "" o "recetas" (este intérprete) o el nombre de un motor nativo (p. ej. "snmp").
	Motor          string `json:"motor,omitempty"`
	IntervaloMinMs int    `json:"intervalo_min_ms,omitempty"`
}

// Fabrica son las credenciales e IPs de fábrica (públicas).
type Fabrica struct {
	Usuario   string   `json:"usuario"`
	Clave     string   `json:"clave"`
	SoloClave bool     `json:"solo_clave,omitempty"`
	IPs       []string `json:"ips,omitempty"`
}

// ReglaHuella reconoce el panel por su página inicial. Todas las condiciones presentes en
// una regla deben cumplirse; basta con que se cumpla una regla de la receta.
// Las comparaciones no distinguen mayúsculas.
type ReglaHuella struct {
	Cabecera         string   `json:"cabecera,omitempty"`          // nombre de la cabecera
	CabeceraContiene string   `json:"cabecera_contiene,omitempty"` // texto que debe contener
	CuerpoContiene   []string `json:"cuerpo_contiene,omitempty"`   // todos deben aparecer
}

// Alternativa es una forma de entrar (p. ej. el login clásico o el nuevo de una marca).
type Alternativa struct {
	Nombre string            `json:"nombre,omitempty"`
	Fijar  map[string]string `json:"fijar,omitempty"` // variables constantes si esta alternativa vale
	Pasos  []Paso            `json:"pasos"`
}

// Paso es una petición con lo que hay que sacar de su respuesta y comprobar.
type Paso struct {
	Calcular []Calculo            `json:"calcular,omitempty"` // antes de la petición
	Peticion Peticion             `json:"peticion"`
	Extraer  map[string]Extractor `json:"extraer,omitempty"`
	Exigir   *Exigencia           `json:"exigir,omitempty"`
	Errores  []ErrorConocido      `json:"errores,omitempty"`
}

// Calculo crea una variable a partir de un texto con variables, aplicando una
// transformación segura (no ejecuta código): "" (texto tal cual), "md5" (hex en minúsculas),
// "md5_mayus" (hex en mayúsculas), "base64", "json" (escapado para ir dentro de comillas de
// un JSON) o "url" (escapado para la URL).
type Calculo struct {
	Var   string `json:"var"`
	Texto string `json:"texto"`
	Op    string `json:"op,omitempty"`
}

// Peticion HTTP a la antena. Los textos admiten variables ${nombre}.
// Las cabeceras cuyo valor queda vacío tras sustituir variables no se envían.
type Peticion struct {
	Metodo      string            `json:"metodo,omitempty"` // GET por defecto
	Ruta        string            `json:"ruta"`             // debe empezar por "/"
	Formulario  map[string]string `json:"formulario,omitempty"`
	CuerpoTexto string            `json:"cuerpo_texto,omitempty"`
	Cabeceras   map[string]string `json:"cabeceras,omitempty"`
	Cookie      string            `json:"cookie,omitempty"`
	Basica      bool              `json:"basica,omitempty"`   // autenticación básica con usuario/clave
	Opcional    bool              `json:"opcional,omitempty"` // si falla, se sigue
}

// Extractor saca un texto de una respuesta. Se prueba en este orden: JSON, regex, cabecera,
// pares del cuerpo. JSON y Regex admiten alternativas (la primera que dé valor).
type Extractor struct {
	JSON        []string `json:"json,omitempty"`  // rutas tipo "wireless.sta[0].signal" o "[0].signal"
	Regex       []string `json:"regex,omitempty"` // primer grupo, o todo si no hay grupos
	Cabecera    string   `json:"cabecera,omitempty"`
	ParesCuerpo bool     `json:"pares_cuerpo,omitempty"` // "k=v;k2=v2" con los pares del cuerpo
	Cookie      string   `json:"cookie,omitempty"`       // valor de una cookie que pone la respuesta
	URL         []string `json:"url,omitempty"`          // regex sobre la URL final (tras redirecciones)
}

// Exigencia: condiciones para dar el paso por bueno.
type Exigencia struct {
	Variables      []string `json:"variables,omitempty"`
	CuerpoContiene string   `json:"cuerpo_contiene,omitempty"`
	JSONValido     bool     `json:"json_valido,omitempty"`
	CuerpoRegex    string   `json:"cuerpo_regex,omitempty"`
	// Mensaje: si se da, no cumplir la exigencia es un error definitivo con este texto
	// (p. ej. «Contraseña incorrecta»); si no, se prueba la siguiente alternativa.
	Mensaje string `json:"mensaje,omitempty"`
}

// ErrorConocido traduce una respuesta a un mensaje claro y corta el intento de entrar.
type ErrorConocido struct {
	Estados        []int  `json:"estados,omitempty"`
	CuerpoContiene string `json:"cuerpo_contiene,omitempty"`
	CuerpoRegex    string `json:"cuerpo_regex,omitempty"`
	Mensaje        string `json:"mensaje"`
}

// ConsultaRol averigua si el equipo es la estación o el punto de acceso.
type ConsultaRol struct {
	Peticion Peticion   `json:"peticion"`
	Valor    Extractor  `json:"valor"`
	Reglas   []ReglaRol `json:"reglas"` // en orden; la primera cuyo texto aparezca
}

// ReglaRol: si el valor contiene Contiene, el rol es Rol ("estacion" o "ap").
type ReglaRol struct {
	Contiene string `json:"contiene"`
	Rol      string `json:"rol"`
}

// Lectura de la señal.
type Lectura struct {
	SoloEn         string    `json:"solo_en,omitempty"` // "estacion": no leer en el AP
	Peticion       Peticion  `json:"peticion"`
	Valor          Extractor `json:"valor"`
	Divisor        float64   `json:"divisor,omitempty"`         // p. ej. 10 si da décimas de dB
	Rango          []int     `json:"rango,omitempty"`           // [min, max] válidos
	PositivoCaduca bool      `json:"positivo_caduca,omitempty"` // un valor >= 0 = sesión caducada (salvo si la respuesta dice que hay enlace)
	// CaducaSiContiene: si la respuesta contiene alguno de estos textos (p. ej. la página de
	// login), la sesión ha caducado y hay que volver a entrar.
	CaducaSiContiene []string `json:"caduca_si_contiene,omitempty"`
	// EnlaceSiContiene: si la respuesta contiene alguno de estos textos, la antena está enlazada
	// con la otra, aunque la cifra no sea válida (p. ej. «Connected to» de «iw dev wlan0 link»).
	// Así la app distingue «sin enlace» de «enlace activo, lectura no válida».
	EnlaceSiContiene []string `json:"enlace_si_contiene,omitempty"`
}

// Roles.
const (
	RolEstacion = "estacion"
	RolAP       = "ap"
)
