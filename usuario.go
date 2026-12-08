package usuarios

import (
	"errors"
	"strings"
)

// Estructura principal del usuario.
type Usuario struct {
	ID     string
	Nombre string
	Correo string
}

// NewUsuario crea y devuelve un nuevo usuario.
func NewUsuario(id string, nombre string, correo string) *Usuario {

	// Creamos una nueva instancia de Usuario.
	nuevoUsuario := &Usuario{
		ID:     id,
		Nombre: nombre,
		Correo: correo,
	}

	// Devolvemos el usuario creado.
	return nuevoUsuario
}

// ValidarUsuario comprueba que los datos del usuario sean correctos.
func ValidarUsuario(usuario Usuario) error {

	// Verificamos que el identificador no esté vacío.
	if strings.TrimSpace(usuario.ID) == "" {
		return errors.New("el identificador del usuario es obligatorio")
	}

	// Verificamos que el nombre no esté vacío.
	if strings.TrimSpace(usuario.Nombre) == "" {
		return errors.New("el nombre del usuario es obligatorio")
	}

	// Verificamos que el correo no esté vacío.
	if strings.TrimSpace(usuario.Correo) == "" {
		return errors.New("el correo electrónico es obligatorio")
	}

	// Si todas las validaciones pasan, no existe ningún error.
	return nil
}

// Editar modifica el nombre y el correo de un usuario.
func (g *GestorUsuarios) Editar(id string, nuevoNombre string, nuevoCorreo string) error {

	// Buscamos el usuario por su identificador.
	for i, usuario := range g.usuarios {

		if usuario.ID == id {

			// Creamos una copia con los nuevos datos.
			usuarioEditado := Usuario{
				ID:     usuario.ID,
				Nombre: nuevoNombre,
				Correo: nuevoCorreo,
			}

			// Validamos los nuevos datos.
			if err := ValidarUsuario(usuarioEditado); err != nil {
				return err
			}

			// Actualizamos el usuario en el slice.
			g.usuarios[i] = usuarioEditado

			return nil
		}
	}

	// Si no encontramos el usuario, devolvemos un error.
	return errors.New("no existe un usuario con ese ID")
}
