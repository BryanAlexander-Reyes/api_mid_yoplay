package routers

import (
	"api_mid_yoplay/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

// ADVERTENCIA PARA TODOS LOS DESARROLLADORES:
// NO eliminar rutas de otros desarrolladores. Si hay rutas que generan conflicto en la ejecución del programa, por favor comentarear la ruta, y al momento de hacer push, descomentarear la misma.

func init() {
    beego.Router("/", &controllers.MainController{})
	beego.Router("api/v1/encuentro/:id", &controllers.Encuentro_midController{}, "get:GetOne") // K
	beego.Router("api/v1/encuentro", &controllers.Encuentro_midController{}, "get:GetAll") // K
	beego.Router("api/v1/torneo/:id",&controllers.TorneoController{}, "get:CrearTorneos")
	beego.Router("api/v1/info-torneo/", &controllers.Info_torneo_midController{}, "get:GetAll") // K
	beego.Router("api/v1/info-torneo/:id", &controllers.Info_torneo_midController{}, "get:GetOne") // K
	beego.Router("api/v1/info-torneo/:id/generar-encuentros", &controllers.Info_torneo_midController{}, "post:GenerarEncuentros") // K
	beego.Router("api/v1/encuentro/:id", &controllers.Encuentro_midController{}, "get:GetOne")
	beego.Router("api/v1/encuentro", &controllers.Encuentro_midController{}, "get:GetAll")
	beego.Router("api/v1/torneo/:id",&controllers.TorneoController{}, "get:CrearTorneos")
	beego.Router("api/v1/info-torneo/", &controllers.Info_torneo_midController{}, "get:GetAll")
	beego.Router("api/v1/info-torneo/:id", &controllers.Info_torneo_midController{}, "get:GetOne")
	beego.Router("/api/creacion-usuario",&controllers.RegistroController{}, "post:CrearUsuario")
	beego.Router("/api/enviarcorreoregistro",&controllers.MidCorreoRegistroController{}, "post:EnviarCorreoRegistro")
	beego.Router("/api/verificarcodigocorreo",&controllers.VerificarCodigoCorreo{}, "post:VerificarCodigo")
	beego.Router("/api/torneo", &controllers.TorneoController{}, "post:CrearTorneos")
	beego.Router("/api/reglamento",&controllers.ReglamentoMIDController{},"post:CrearReglamento",)	
	beego.Router("/api/equipo/registro",&controllers.EquipoMIDController{},"post:Post",) 
	beego.Router("/api/recuperarcontrasena",&controllers.MidRecuperarContrasenaController{}, "post:RecuperarContrasena")
	beego.Router("/api/cambiarcontrasena",&controllers.MidRecuperarContrasenaController{}, "put:CambiarContrasena")
	beego.Router("/api/v1/usuario/:id", &controllers.Info_usuario_midController{}, "get:GetOne")
	beego.Router("/api/v1/torneos-inscritos", &controllers.TorneosInscritosMIDController{}, "get:GetAll")
	beego.Router("/api/v1/usuario/:id", &controllers.Info_usuario_midController{}, "get:GetOne")	
	beego.Router("/api/login",&controllers.MidLoginController{},"post:IniciarSeSion",)
	beego.Router("/api/loginGoogle",&controllers.MidLoginGoogleController{},"post:IniciarSesionGoogle",)
	beego.Router("/api/vincularGoogle",&controllers.MidLoginGoogleController{},"post:VincularGoogle",)
	beego.Router("/api/tipo_deporte",&controllers.TorneoController{},"get:ConsultarDeportes")
	beego.Router("/api/tipo_distribucion",&controllers.TorneoController{},"get:ConsultarDistribuciones")
}
