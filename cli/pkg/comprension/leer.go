package comprension

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Rule: Prohibido usar 'else'
// FND-356: en YAML, « #» sin comillas abre un comentario y corta el texto ahí sin avisar. Un banco no trae comentarios,
// así que uno es casi seguro un texto cortado («el motivo «Mergear #367»» llegaba al panel como «el motivo «Mergear»).

// LeerBanco lee las preguntas que escribió la IA (YAML o JSON) y rechaza el YAML con comentarios.
func LeerBanco(datos []byte) (Banco, error) {
	var raiz yaml.Node
	if err := yaml.Unmarshal(datos, &raiz); err != nil {
		return Banco{}, fmt.Errorf("las preguntas no son YAML ni JSON válido: %w", err)
	}
	if n := conComentario(&raiz); n != nil {
		return Banco{}, fmt.Errorf("la línea %d trae un comentario (« #»): en YAML corta el texto ahí, y la persona lo vería cortado. Pon ese texto entre comillas", n.Line)
	}
	var b Banco
	if err := raiz.Decode(&b); err != nil {
		return Banco{}, fmt.Errorf("las preguntas no son YAML ni JSON válido: %w", err)
	}
	return b, nil
}

// conComentario devuelve el primer nodo con un comentario, o nil.
func conComentario(n *yaml.Node) *yaml.Node {
	if n.LineComment != "" || n.HeadComment != "" || n.FootComment != "" {
		return n
	}
	for _, h := range n.Content {
		if c := conComentario(h); c != nil {
			return c
		}
	}
	return nil
}
