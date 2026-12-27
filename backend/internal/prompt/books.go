package prompt

import "strings"

var english = Book{
	openingReal:  "Hi, I'm FirstHour, an AI assistant helping a family look for %[1]s, who is missing. %[1]s has %[2]s. Have you seen anyone like that?",
	openingDrill: "Hi, I'm FirstHour, an AI assistant. This is only a practice drill. We're looking for %[1]s, who has %[2]s. Have you seen anyone like that?",

	look:          "Thank you for helping. %[1]s often goes to %[2]s. Could you look there first?",
	check:         "One moment, I have news. %[1]s may have just been seen at %[2]s. Could you look there now?",
	confirmed:     "One moment, I have good news. Two people have now seen %[1]s at %[2]s. Please head there calmly, and call 911 if anyone needs help.",
	thanks:        "One moment, I have good news. A searcher has just found %[1]s at %[2]s, where you said. Thank you. Your call made the difference.",
	coachApproach: "If you can see %[1]s now, walk up slowly from the front and say your name.",
	coachStay:     "Please stay close, without holding on, and call 911 if anyone is hurt.",
	family:        "Now I'll connect you with %[2]s, who is family to %[1]s, so that you can talk. Please stay on the line. I will leave the call, so it stays private.",

	stillThere:  "Are you still there?",
	goodbye:     "I have to go now. Thank you for helping. If someone is in danger, please call 911. Goodbye.",
	searchOver:  "The search for %[1]s is over, so you can stop looking. Thank you for helping. Goodbye.",
	removed:     "Of course. This phone is off our list now, and we will not call it again. Goodbye.",
	didNotCatch: "Sorry, I missed that. Could you say it once more?",
}

// The Spanish and Hindi texts say the same as the English ones. They avoid
// wording that depends on whether the missing person is a man or a woman, as far
// as the language allows.
var spanish = Book{
	openingReal:  "Hola, soy FirstHour, un asistente de inteligencia artificial. Una familia no encuentra a %[1]s y pide ayuda. Lleva %[2]s. ¿Ha visto a alguien así?",
	openingDrill: "Hola, soy FirstHour, un asistente de inteligencia artificial. Esto es solo un simulacro. Buscamos a %[1]s. Lleva %[2]s. ¿Ha visto a alguien así?",

	look:          "Gracias por ayudar. Un lugar habitual de %[1]s es %[2]s. ¿Podría mirar allí primero?",
	check:         "Un momento, tengo noticias. Puede que acaben de ver a %[1]s en %[2]s. ¿Podría ir a mirar ahora?",
	confirmed:     "Un momento, tengo buenas noticias. Dos personas ya han visto a %[1]s en %[2]s. Vaya hacia allí con calma, y llame al 911 si alguien necesita ayuda.",
	thanks:        "Un momento, tengo buenas noticias. Acaban de encontrar a %[1]s en %[2]s, donde usted dijo. Gracias. Su llamada marcó la diferencia.",
	coachApproach: "Si puede ver a %[1]s ahora, acérquese despacio y de frente, y diga cómo se llama usted.",
	coachStay:     "Quédese cerca, sin sujetar a nadie, y llame al 911 si hay alguien herido.",
	family:        "Ahora le comunico con %[2]s, de la familia de %[1]s, para que puedan hablar. Quédese en la línea, por favor. Yo dejo la llamada, así que será privada.",

	stillThere:  "¿Sigue ahí?",
	goodbye:     "Tengo que irme. Gracias por ayudar. Si alguien está en peligro, llame al 911. Adiós.",
	searchOver:  "La búsqueda de %[1]s ha terminado, así que ya puede dejar de buscar. Gracias por ayudar. Adiós.",
	removed:     "Por supuesto. Este teléfono ya no está en nuestra lista y no volveremos a llamar. Adiós.",
	didNotCatch: "Perdón, no lo entendí bien. ¿Podría repetirlo?",

	tidy: strings.NewReplacer(" de el ", " del ", " a el ", " al "),
}

var hindi = Book{
	openingReal:  "नमस्ते, मैं FirstHour हूँ, एक ए आई सहायक। एक परिवार को %[1]s की तलाश है, जो लापता हैं। पहचान है: %[2]s। क्या आपने ऐसे किसी व्यक्ति को देखा है?",
	openingDrill: "नमस्ते, मैं FirstHour हूँ, एक ए आई सहायक। यह केवल एक अभ्यास है। हमें %[1]s की तलाश है। पहचान है: %[2]s। क्या आपने ऐसे किसी व्यक्ति को देखा है?",

	look:          "मदद के लिए धन्यवाद। %[1]s की एक पसंदीदा जगह है %[2]s। कृपया पहले वहाँ देख लें।",
	check:         "एक मिनट, एक नई ख़बर है। हो सकता है कि किसी ने %[1]s को अभी-अभी %[2]s के पास देखा हो। कृपया वहाँ जाकर देखें।",
	confirmed:     "एक मिनट, अच्छी ख़बर है। दो लोगों ने %[1]s को %[2]s के पास देखा है। कृपया आराम से वहाँ जाएँ, और किसी को मदद की ज़रूरत हो तो 911 पर फ़ोन करें।",
	thanks:        "एक मिनट, अच्छी ख़बर है। %[1]s का पता चल गया है, वहीं जहाँ आपने बताया था: %[2]s। धन्यवाद। आपके फ़ोन से बहुत मदद मिली।",
	coachApproach: "अगर %[1]s अभी आपके सामने हैं, तो सामने से धीरे-धीरे पास जाएँ और अपना नाम बताएँ।",
	coachStay:     "कृपया उनके पास रहें, पर उन्हें पकड़ें नहीं। किसी को चोट लगी हो तो 911 पर फ़ोन करें।",
	family:        "अब %[1]s के परिवार से %[2]s को जोड़ा जा रहा है, ताकि आप बात कर सकें। कृपया लाइन पर बने रहें। इसके बाद यह बातचीत निजी रहेगी।",

	stillThere:  "क्या आप अभी भी लाइन पर हैं?",
	goodbye:     "अब मुझे जाना होगा। मदद के लिए धन्यवाद। अगर कोई ख़तरे में है, तो कृपया 911 पर फ़ोन करें। नमस्ते।",
	searchOver:  "%[1]s की तलाश पूरी हो गई है, इसलिए अब ढूँढने की ज़रूरत नहीं है। मदद के लिए धन्यवाद। नमस्ते।",
	removed:     "ज़रूर। यह फ़ोन नंबर हमारी सूची से हटा दिया गया है, और यहाँ फिर फ़ोन नहीं किया जाएगा। नमस्ते।",
	didNotCatch: "माफ़ कीजिए, ठीक से सुनाई नहीं दिया। कृपया एक बार फिर बताएँ।",
}
