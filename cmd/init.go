package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/geomark27/sailcast/internal/userconfig"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Configura las credenciales de los providers cloud",
	Long: `Asistente interactivo para configurar las credenciales de AWS, Azure y GCP.
Las credenciales se guardan en ~/.config/sailcast/config.yaml (permisos 0600).
El archivo sailcast.yaml del proyecto no almacena secrets.`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

var scanner = bufio.NewReader(os.Stdin)

func runInit(_ *cobra.Command, _ []string) error {
	existing, err := userconfig.Load()
	if err != nil {
		return err
	}

	fmt.Println()
	fmt.Println("Configuración de SailCast")
	fmt.Println("──────────────────────────────────────────")

	// Si ya hay config guardada, preguntar antes de sobreescribir
	hasExisting := existing.AWS.IsConfigured() || existing.Azure.IsConfigured() || existing.GCP.IsConfigured()
	if hasExisting {
		path, _ := userconfig.ConfigPath()
		fmt.Printf("Ya existe una configuración en: %s\n", path)
		if !promptConfirm("¿Deseas sobreescribirla?", false) {
			fmt.Println("Sin cambios.")
			return nil
		}
	}

	cfg := &userconfig.UserConfig{}

	// ── AWS ──────────────────────────────────────────────────────────────────
	fmt.Println()
	fmt.Println("── AWS ──────────────────────────────────────────────")
	fmt.Println("  ℹ Para obtener tus keys:")
	fmt.Println("    https://console.aws.amazon.com/iam/home#/security_credentials")
	fmt.Println("    IAM → Users → tu usuario → Security credentials → Create access key")
	fmt.Println()
	if promptConfirm("¿Configurar AWS?", true) {
		cfg.AWS.AccessKeyID = promptRequired("  Access Key ID")
		cfg.AWS.SecretAccessKey = promptSecret("  Secret Access Key")
		cfg.AWS.Region = promptWithDefault("  Región", "us-east-1")
		fmt.Println("  ✓ AWS configurado")
	}

	// ── Azure ─────────────────────────────────────────────────────────────────
	fmt.Println()
	fmt.Println("── Azure ─────────────────────────────────────────────")
	fmt.Println("  ℹ Para obtener tus credenciales:")
	fmt.Println("    https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade")
	fmt.Println("    Azure Active Directory → App registrations → tu app → Certificates & secrets")
	fmt.Println()
	if promptConfirm("¿Configurar Azure?", false) {
		cfg.Azure.SubscriptionID = promptRequired("  Subscription ID")
		cfg.Azure.TenantID = promptRequired("  Tenant ID")
		cfg.Azure.ClientID = promptRequired("  Client ID")
		cfg.Azure.ClientSecret = promptSecret("  Client Secret")
		fmt.Println("  ✓ Azure configurado")
	}

	// ── GCP ───────────────────────────────────────────────────────────────────
	fmt.Println()
	fmt.Println("── GCP ───────────────────────────────────────────────")
	fmt.Println("  ℹ Para obtener tus credenciales:")
	fmt.Println("    https://console.cloud.google.com/apis/credentials")
	fmt.Println("    IAM & Admin → Service Accounts → tu cuenta → Keys → Add Key → JSON")
	fmt.Println()
	if promptConfirm("¿Configurar GCP?", false) {
		cfg.GCP.ProjectID = promptRequired("  Project ID")
		cfg.GCP.CredentialsFile = promptRequired("  Ruta al archivo credentials.json")
		fmt.Println("  ✓ GCP configurado")
	}

	if err := userconfig.Save(cfg); err != nil {
		return fmt.Errorf("no se pudo guardar la configuración: %w", err)
	}

	path, _ := userconfig.ConfigPath()
	fmt.Println()
	fmt.Printf("✓ Configuración guardada en: %s\n", path)
	fmt.Println()
	fmt.Println("Ahora puedes ejecutar:")
	fmt.Println("  sailcast collect")
	return nil
}

func promptRequired(label string) string {
	for {
		fmt.Printf("%s: ", label)
		text, _ := scanner.ReadString('\n')
		text = strings.TrimSpace(text)
		if text != "" {
			return text
		}
		fmt.Println("  Este campo es requerido.")
	}
}

func promptWithDefault(label, defaultVal string) string {
	fmt.Printf("%s [%s]: ", label, defaultVal)
	text, _ := scanner.ReadString('\n')
	text = strings.TrimSpace(text)
	if text == "" {
		return defaultVal
	}
	return text
}

// promptSecret lee una contraseña sin mostrarla en pantalla.
// En entornos no interactivos (CI, pipes) lee normalmente.
func promptSecret(label string) string {
	fmt.Printf("%s: ", label)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		secret, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err == nil {
			return string(secret)
		}
	}
	// fallback para CI o redirección de stdin
	text, _ := scanner.ReadString('\n')
	return strings.TrimSpace(text)
}

func promptConfirm(label string, defaultYes bool) bool {
	hint := "[S/n]"
	if !defaultYes {
		hint = "[s/N]"
	}
	fmt.Printf("%s %s: ", label, hint)
	text, _ := scanner.ReadString('\n')
	text = strings.TrimSpace(strings.ToLower(text))
	if text == "" {
		return defaultYes
	}
	return text == "s" || text == "si" || text == "sí" || text == "y" || text == "yes"
}
