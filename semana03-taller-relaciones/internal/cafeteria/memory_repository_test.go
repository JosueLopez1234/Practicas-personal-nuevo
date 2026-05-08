package cafeteria

import (
	"errors"
	"testing"
)

func TestGuardar_debealmacenarunproducto(t *testing.T) {
	// Arrange
	repo := NewRepoMemoria()
	p := Producto{ID: 1, Nombre: "Prueba", Precio: 5.5, Stock: 10, Categoria: "Snack"}

	// Act
	err := repo.GuardarProducto(p)

	// Assert
	if err != nil {
		t.Errorf("error al guardar producto: %v", err)
	}

	if len(repo.ListarProductos()) != 1 {
		t.Errorf("el producto no se guardó en el repositorio")
	}
}

func TestObtenerProducto_deberiaRetornarErrorSiNoExiste(t *testing.T) {
	// Arrange
	repo := NewRepoMemoria()

	// Act
	_, err := repo.ObtenerProducto(99)

	// Assert
	if !errors.Is(err, ErrProductonoencontrado) {
		t.Errorf("Se esperaba ErrProductonoencontrado, pero se obtuvo: %v", err)
	}
}
func TestBuscarPorNombre_existe(t *testing.T) {
	//Arrange
	repo := NewMemoryRepository()
	p := Producto{ID: 1, Nombre: "Prueba", Precio: 5.5, Stock: 10, Categoria: "Snack"}
	repo.Guardar(p)
	//Act
	resultado, err := repo.Buscarpornombre("Prueba")
	//Assert
	if err != nil {
		t.Fatalf("error al buscar producto: %v", err)
	}
	if resultado.Id != 1 {
		t.Error("Se esperaba el error ErrNoEncontrado, pero se obtuvo: %v", err)
	}
}
func TestBuscarPorNombre(t *testing.T) {
	p := models.Producto()
	casos := []struct {
		nombre      string
		busqueda    string
		quiereError error
		quiereID    int
	}{
		{nombre: "esciste exacto", busqueda: "Cafe"},
		{nombre: "no existe", busqueda: "Leche"},
		{nombre: "nombre vacio", busqueda: ""},
	}
	for_, c:= range casos {
		t.Run(c.nombre, func(t *testing.T) {
			resultado, err :=repo.BuscarporNombre(c.busqueda)
			if !errors.IS(err, c.quiereError){
				t.Errorf("Se esperaba el error: %v",c.quiereError , err)
			}
			if c,quiereID !=0 && resultado.ID !=c.quiereID {
				t.Errorf("Se esperaba el producto con ID pero se obtuvo", cquiereID)
			}
		})
	}
}