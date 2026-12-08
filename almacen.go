package usuarios

import "errors"

// GestorUsuarios administra la colección de usuarios.
type GestorUsuarios struct {
	usuarios []Usuario
}

// NewGestorUsuarios crea un nuevo gestor de usuarios.
func NewGestorUsuarios() *GestorUsuarios {
	return &GestorUsuarios{
		usuarios: make([]Usuario, 0),
	}
}

// Agregar incorpora un usuario a la colección.
func (g *GestorUsuarios) Agregar(usuario Usuario) error {

	// Validamos los datos del usuario.
	if err := ValidarUsuario(usuario); err != nil {
		return err
	}

	// Comprobamos si el ID ya existe.
	for _, existente := range g.usuarios {
		if existente.ID == usuario.ID {
			return errors.New("ya existe un usuario con ese ID")
		}
	}

	// Si no existe, agregamos el usuario.
	g.usuarios = append(g.usuarios, usuario)

	return nil
}

// Listar devuelve la lista de usuarios registrados.
func (g *GestorUsuarios) Listar() []Usuario {
	// Creamos una copia de la lista de usuarios.
	resultado := make([]Usuario, len(g.usuarios))

	// Copiamos los usuarios registrados.
	copy(resultado, g.usuarios)

	// Devolvemos la lista.
	return resultado
}

// Eliminar elimina un usuario de la colección mediante su ID.
func (g *GestorUsuarios) Eliminar(id string) error {

	// Buscamos el usuario por su identificador.
	for i, usuario := range g.usuarios {

		if usuario.ID == id {

			// Eliminamos el usuario de la colección.
			g.usuarios = append(g.usuarios[:i], g.usuarios[i+1:]...)

			return nil
		}
	}

	// Si no encontramos el usuario, devolvemos un error.
	return errors.New("no existe un usuario con ese ID")
}
