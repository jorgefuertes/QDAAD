package tui

import "github.com/jorgefuertes/QDAAD/internal/definitions/language"

// What the menu says, in each language it says it in.
//
// A struct of fields and not a map of strings, and that is the whole point: a
// line added in one language and forgotten in the other does not compile. A
// map would give an empty string and a screen with a blank where a question
// should be, which is the kind of thing nobody notices until a player is
// looking at it.
//
// The English is not a translation of the Spanish. These are two editions of
// the same screen and each is written in its own language — "Clave" is what a
// Spanish screen of 1989 asked for and "Password" is what an English one did.
type text struct {
	// The first screen, before anybody has signed in.
	welcome  string
	driving  string
	language string
	choose   string
	// noAdventures marks a language the menu speaks and the catalogue holds
	// nothing in. Said in the language it is about, not in the screen's: see
	// ChooseLanguage.
	noAdventures string

	// Signing in and signing up.
	signIn   string
	signUp   string
	name     string
	password string
	again    string
	email    string
	emailWhy string
	noMatch  string
	wrong    string
	// What the store refuses a sign-up for, said here rather than taken from
	// the error: the store's words are English because the code is, and a
	// Spanish screen that answers in English is a Spanish screen with a hole
	// in it. See reason.
	badName      string
	reservedName string
	shortPass    string
	longPass     string
	badEmail     string
	welcomeBack  string
	signedUp     string
	taken        string
	emailTaken   string

	// The menu proper.
	nothingHere string
	chooseWork  string
	choosePort  string
	choosePart  string
	part        string
	parts       string
	tooSmall    string
	noneFit     string
	needs       string
	yourWindow  string

	// Getting about.
	// disconnect is a row, and only on the first screen: everywhere else
	// escape goes back. See SignIn.
	disconnect string
	anyKey     string
	bye        string

	// Playing.
	loading   string
	newGame   string
	continued string
	// takenOver and stillSaved are the two lines a player sees when another
	// connection has claimed the game they were in. See TakenOver.
	takenOver  string
	stillSaved string
}

var texts = map[language.Language]text{
	language.LanguageSpanish: {
		welcome:      "QDAAD — aventuras conversacionales",
		driving:      "Elige con cursores e Intro. Esc para salir.",
		language:     "Idioma",
		choose:       "Elija",
		noAdventures: "no hay aventuras disponibles",

		signIn:   "Entrar",
		signUp:   "Registrarse",
		name:     "Nombre",
		password: "Clave",
		again:    "Repita la clave",
		email:    "Correo (puede dejarlo en blanco)",
		emailWhy: "Sin correo no podremos enviarle una clave nueva si la olvida.",
		noMatch:  "Las dos claves no son la misma.",
		wrong:    "Ese nombre y esa clave no concuerdan.",
		badName: "Un nombre son de 3 a 24 letras, cifras, espacios, " +
			"guiones o guiones bajos, y empieza por letra o cifra.",
		reservedName: "Ese nombre está reservado.",
		shortPass:    "La clave ha de tener al menos %d caracteres.",
		longPass:     "La clave no puede pasar de %d bytes, y una letra acentuada son dos.",
		badEmail:     "Eso no es una dirección de correo.",

		welcomeBack: "Bienvenido de nuevo",
		signedUp:    "Queda registrado",
		taken:       "Ese nombre ya es de alguien.",
		emailTaken:  "Ese correo ya es de alguien.",

		nothingHere: "No hay ninguna aventura en este idioma.",
		chooseWork:  "Aventura",
		choosePort:  "Máquina",
		choosePart:  "Parte",
		part:        "parte",
		parts:       "partes",
		tooSmall:    "no cabe",
		noneFit:     "Ninguna cabe en su ventana: agrándela y vuelva a entrar.",
		needs:       "necesita",
		yourWindow:  "su ventana es de",

		disconnect: "Desconectar",
		anyKey:     "Pulse una tecla.",
		bye:        "Hasta la próxima.",

		takenOver:  "Otra conexión se ha quedado con esta partida.",
		stillSaved: "Su partida está guardada: vuelva a elegirla para seguir.",
		loading:    "Cargando",
		newGame:    "Partida nueva",
		continued:  "Continúa donde lo dejó",
	},

	language.LanguageEnglish: {
		welcome:      "QDAAD — text adventures",
		driving:      "Arrows and Enter to choose. Esc to go back.",
		language:     "Language",
		choose:       "Choose",
		noAdventures: "no adventures available",

		signIn:   "Sign in",
		signUp:   "Sign up",
		name:     "Name",
		password: "Password",
		again:    "Password again",
		email:    "Email (you may leave this blank)",
		emailWhy: "Without an address we cannot send you a new password if you forget it.",
		noMatch:  "Those two are not the same password.",
		wrong:    "That is not a name and a password we know.",
		badName: "A name is 3 to 24 letters, digits, spaces, " +
			"hyphens or underscores, and starts with a letter or a digit.",
		reservedName: "That name is kept for the server.",
		shortPass:    "A password is at least %d characters.",
		longPass:     "A password is at most %d bytes, and an accented letter is two.",
		badEmail:     "That is not an email address.",

		welcomeBack: "Welcome back",
		signedUp:    "You are signed up",
		taken:       "Somebody already has that name.",
		emailTaken:  "Somebody already has that address.",

		nothingHere: "There is nothing in that language here.",
		chooseWork:  "Adventure",
		choosePort:  "Machine",
		choosePart:  "Part",
		part:        "part",
		parts:       "parts",
		tooSmall:    "will not fit",
		noneFit:     "None of these fits your window: make it bigger and come back.",
		needs:       "needs",
		yourWindow:  "your window is",

		disconnect: "Disconnect",
		anyKey:     "Press a key.",
		bye:        "Come back soon.",

		takenOver:  "Another connection has taken this game over.",
		stillSaved: "Your game is saved: pick it again to carry on.",
		loading:    "Loading",
		newGame:    "A new game",
		continued:  "Carry on where you left off",
	},
}

// say is the text in one language. The zero value of a Language is Spanish, so
// a caller that never chose gets a Spanish screen rather than an empty one.
func say(l language.Language) text {
	if t, known := texts[l]; known {
		return t
	}

	return texts[language.LanguageSpanish]
}
