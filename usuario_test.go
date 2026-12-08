package usuarios

import "testing"

// Comprobamos que se pueda crear un usuario correctamente.
func TestNewUsuario(t *testing.T) {

	// Creamos un usuario de prueba.
	usuario := NewUsuario("001", "Carlos", "carlos@gmail.com")

	// Verificamos que los datos se hayan asignado correctamente.
	if usuario.ID != "001" {
		t.Error("El ID del usuario es incorrecto")
	}

	if usuario.Nombre != "Carlos" {
		t.Error("El nombre del usuario es incorrecto")
	}

	if usuario.Correo != "carlos@gmail.com" {
		t.Error("El correo del usuario es incorrecto")
	}
}

// Comprobamos que la validación del usuario funcione.
func TestValidarUsuario(t *testing.T) {

	// Creamos un usuario con datos válidos.
	usuario := Usuario{
		ID:     "001",
		Nombre: "Carlos",
		Correo: "carlos@gmail.com",
	}

	// Ejecutamos la validación.
	err := ValidarUsuario(usuario)

	// Comprobamos que no exista ningún error.
	if err != nil {
		t.Errorf("No se esperaba un error: %v", err)
	}
}

// Comprobamos que el gestor agregue un usuario correctamente.
func TestAgregarUsuario(t *testing.T) {
	// Creamos un gestor de usuarios.
	gestor := NewGestorUsuarios()

	// Creamos un usuario de prueba.
	usuario := NewUsuario("002", "Pedro", "pedro@gmail.com")

	// Agregamos el usuario al gestor.
	err := gestor.Agregar(*usuario)

	// Comprobamos que no exista ningún error.
	if err != nil {
		t.Fatalf("No se esperaba un error: %v", err)
	}

	// Comprobamos que el usuario se haya almacenado.
	if len(gestor.usuarios) != 1 {
		t.Errorf("Se esperaba 1 usuario, se encontraron %d", len(gestor.usuarios))
	}

	// Comprobamos que el ID sea correcto.
	if gestor.usuarios[0].ID != "002" {
		t.Errorf("El ID del usuario es incorrecto")
	}
}

// Comprobamos que no se permita registrar usuarios con ID duplicado.
func TestAgregarUsuarioDuplicado(t *testing.T) {

	// Creamos un gestor de usuarios.
	gestor := NewGestorUsuarios()

	// Creamos el primer usuario.
	usuario1 := NewUsuario("003", "Carlos", "carlos@gmail.com")

	// Registramos el primer usuario.
	err := gestor.Agregar(*usuario1)
	if err != nil {
		t.Fatalf("No se esperaba un error al agregar el primer usuario: %v", err)
	}

	// Creamos otro usuario con el mismo ID.
	usuario2 := NewUsuario("003", "Pedro", "pedro@gmail.com")

	// Intentamos registrar el segundo usuario.
	err = gestor.Agregar(*usuario2)

	// Comprobamos que se produzca un error.
	if err == nil {
		t.Error("Se esperaba un error porque el ID ya existe")
	}

	// Comprobamos que solamente exista un usuario.
	if len(gestor.usuarios) != 1 {
		t.Errorf("Se esperaba 1 usuario, se encontraron %d", len(gestor.usuarios))
	}
}

// Comprobamos que no se permita registrar usuarios con ID duplicado.
func TestAgregarUsuarioDuplicados(t *testing.T) {

	// Creamos un gestor de usuarios.
	gestor := NewGestorUsuarios()

	// Creamos el primer usuario.
	usuario1 := NewUsuario("003", "Carlos", "carlos@gmail.com")

	// Registramos el primer usuario.
	err := gestor.Agregar(*usuario1)
	if err != nil {
		t.Fatalf("No se esperaba un error al agregar el primer usuario: %v", err)
	}

	// Creamos otro usuario con el mismo ID.
	usuario2 := NewUsuario("003", "Pedro", "pedro@gmail.com")

	// Intentamos registrar el segundo usuario.
	err = gestor.Agregar(*usuario2)

	// Comprobamos que se produzca un error.
	if err == nil {
		t.Error("Se esperaba un error porque el ID ya existe")
	}

	// Comprobamos que solamente exista un usuario.
	if len(gestor.usuarios) != 1 {
		t.Errorf("Se esperaba 1 usuario, se encontraron %d", len(gestor.usuarios))
	}
}

func TestEditarUsuario(t *testing.T) {
	gestor := NewGestorUsuarios()

	// Registramos un usuario inicial.
	usuario := NewUsuario("2525", "Martha", "martha@gmail.com")

	err := gestor.Agregar(*usuario)
	if err != nil {
		t.Fatalf("Error al registrar usuario: %v", err)
	}

	// Editamos el nombre y el correo.
	err = gestor.Editar("2525", "Maria", "maria@gmail.com")
	if err != nil {
		t.Fatalf("Error al editar usuario: %v", err)
	}

	// Obtenemos la lista actualizada.
	lista := gestor.Listar()

	if len(lista) != 1 {
		t.Fatalf("Se esperaba 1 usuario, se encontraron %d", len(lista))
	}

	// Comprobamos que el ID no haya cambiado.
	if lista[0].ID != "2525" {
		t.Errorf("El ID no debe modificarse")
	}

	// Comprobamos los nuevos datos.
	if lista[0].Nombre != "Maria" {
		t.Errorf("El nombre no se actualizó correctamente")
	}

	if lista[0].Correo != "maria@gmail.com" {
		t.Errorf("El correo no se actualizó correctamente")
	}
}

// Comprobamos que no se pueda editar un usuario inexistente.
func TestEditarUsuarioInexistente(t *testing.T) {
	// Creamos un gestor de usuarios.
	gestor := NewGestorUsuarios()

	// Intentamos editar un usuario que no existe.
	err := gestor.Editar("9999", "Carlos", "carlos@gmail.com")

	// Comprobamos que se produzca un error.
	if err == nil {
		t.Error("Se esperaba un error porque el usuario no existe")
	}

	// Comprobamos que la lista siga vacía.
	if len(gestor.Listar()) != 0 {
		t.Error("No debería existir ningún usuario registrado")
	}
}

// Comprobamos que no se permita editar un usuario con el nombre vacío.
func TestEditarUsuarioNombreVacio(t *testing.T) {
	// Creamos un gestor.
	gestor := NewGestorUsuarios()

	// Registramos un usuario inicial.
	usuario := NewUsuario("2525", "Martha", "martha@gmail.com")

	err := gestor.Agregar(*usuario)
	if err != nil {
		t.Fatalf("Error al registrar usuario: %v", err)
	}

	// Intentamos editar el usuario con el nombre vacío.
	err = gestor.Editar("2525", "", "nuevo@gmail.com")

	// Comprobamos que se produzca un error.
	if err == nil {
		t.Error("Se esperaba un error porque el nombre está vacío")
	}

	// Comprobamos que los datos originales no hayan cambiado.
	lista := gestor.Listar()

	if lista[0].Nombre != "Martha" {
		t.Error("El nombre original no debería modificarse")
	}

	if lista[0].Correo != "martha@gmail.com" {
		t.Error("El correo original no debería modificarse")
	}
}

// Comprobamos que no se permita editar un usuario con el correo vacío.
func TestEditarUsuarioCorreoVacio(t *testing.T) {
	// Creamos un gestor de usuarios.
	gestor := NewGestorUsuarios()

	// Registramos un usuario inicial.
	usuario := NewUsuario("2525", "Martha", "martha@gmail.com")

	err := gestor.Agregar(*usuario)
	if err != nil {
		t.Fatalf("Error al registrar usuario: %v", err)
	}

	// Intentamos editar el usuario con el correo vacío.
	err = gestor.Editar("2525", "Maria", "")

	// Comprobamos que se produzca un error.
	if err == nil {
		t.Error("Se esperaba un error porque el correo está vacío")
	}

	// Comprobamos que los datos originales se mantengan.
	lista := gestor.Listar()

	if lista[0].Nombre != "Martha" {
		t.Error("El nombre original no debería modificarse")
	}

	if lista[0].Correo != "martha@gmail.com" {
		t.Error("El correo original no debería modificarse")
	}
}

func TestEliminarUsuario(t *testing.T) {
	gestor := NewGestorUsuarios()

	// Registramos un usuario.
	usuario := NewUsuario("2525", "Martha", "martha@gmail.com")
	err := gestor.Agregar(*usuario)

	if err != nil {
		t.Fatalf("Error al registrar usuario: %v", err)
	}

	// Eliminamos el usuario.
	err = gestor.Eliminar("2525")

	if err != nil {
		t.Fatalf("Error al eliminar usuario: %v", err)
	}

	// Comprobamos que ya no exista.
	lista := gestor.Listar()

	if len(lista) != 0 {
		t.Errorf("El usuario no fue eliminado correctamente")
	}
}

func TestEliminarUsuarioInexistente(t *testing.T) {
	gestor := NewGestorUsuarios()

	// Registramos un usuario.
	usuario := NewUsuario("2525", "Martha", "martha@gmail.com")
	err := gestor.Agregar(*usuario)

	if err != nil {
		t.Fatalf("Error al registrar usuario: %v", err)
	}

	// Intentamos eliminar un ID que no existe.
	err = gestor.Eliminar("9999")

	if err == nil {
		t.Errorf("Se esperaba un error al eliminar un usuario inexistente")
	}

	// Comprobamos que el usuario original siga existiendo.
	lista := gestor.Listar()

	if len(lista) != 1 {
		t.Errorf("El usuario existente no debería haberse eliminado")
	}
}
