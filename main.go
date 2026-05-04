package main

import (
	"log"
	"net/http"
	"os"

	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/config"
	"TRANSANCIONES_COMUNICACIONES_GO_GRUD/routes"

	"github.com/gorilla/mux"
)

// middleware CORS
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//permiten cualquier origen de la peticion
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	config.ConnectDB() //conectar DB

	//RUTAS DE LA API
	r := mux.NewRouter()
	routes.RegisterIntercambioRoutes(r)      //registrar rutas de intercambio
	routes.RegisterContactoWhatsAppRoutes(r) //registrar rutas de contacto whatsapp
	routes.RegisterCalificacionRoutes(r)     //registrar rutas de calificacion
	routes.RegisterReporteRoutes(r)          //registrar rutas de reporte

	port := os.Getenv("INSCRIPCION_CRUD_HTTP_PORT")
	if port == "" {
		port = "8081"
	}

	log.Println("servidor corriendo en el puerto", port)
	http.ListenAndServe(":"+port, enableCORS(r))
}
