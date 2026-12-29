package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// extractTunnelHost extracts the hostname from a tunnel URL like https://xxx.trycloudflare.com
func extractTunnelHost(tunnelURL string) string {
	if strings.HasPrefix(tunnelURL, "https://") {
		url := strings.TrimPrefix(tunnelURL, "https://")
		if idx := strings.Index(url, "/"); idx >= 0 {
			return url[:idx]
		}
		return url
	}
	return ""
}

func tunnelCmd(args []string) error {
	if len(args) > 0 && (args[0] == "provision" || args[0] == "identity" || args[0] == "seal-headless" || args[0] == "unseal-remove") {
		return remoteEnrollmentCmd(args, os.Stdout)
	}
	port := web.DefaultPort
	host := "127.0.0.1"

	for i := 0; i < len(args); i++ {
		switch {
		case (args[i] == "--port" || args[i] == "-p") && i+1 < len(args):
			p, err := strconv.Atoi(args[i+1])
			if err == nil && p > 0 && p <= 65535 {
				port = p
			}
			i++
		case (args[i] == "--host" || args[i] == "-l") && i+1 < len(args):
			host = args[i+1]
			i++
		case args[i] == "--help" || args[i] == "-h":
			tunnelHelp()
			return nil
		}
	}

	ctx := context.Background()

	// 1. Check cloudflared
	fmt.Fprintf(os.Stderr, "🔍 Verificando cloudflared...\n")
	binPath, err := web.EnsureCloudflared(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ %v\n", err)
		fmt.Fprintf(os.Stderr, "\nInstale manualmente:\n")
		fmt.Fprintf(os.Stderr, "  https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/\n")
		return err
	}
	ver := web.CloudflaredVersion(binPath)
	if ver != "" {
		fmt.Fprintf(os.Stderr, "✓ cloudflared encontrado (%s)\n", ver)
	} else {
		fmt.Fprintf(os.Stderr, "✓ cloudflared encontrado em %s\n", binPath)
	}

	// 2. Start tunnel FIRST (to get the public URL)
	// The transport follows the environment: a Named Tunnel when the stable-URL
	// configuration is present, the Quick Tunnel otherwise. Using the Quick
	// Tunnel unconditionally would hand out a random hostname and silently
	// break the installed app.
	if named, ok := web.NamedTunnelConfigFromEnv(); ok {
		fmt.Fprintf(os.Stderr, "🔗 Iniciando Cloudflare Named Tunnel (%s)...\n", named.Hostname)
	} else {
		fmt.Fprintf(os.Stderr, "🔗 Iniciando Cloudflare Quick Tunnel...\n")
	}
	tunnel, err := web.StartConfiguredTunnel(ctx, port)
	if err != nil {
		return fmt.Errorf("failed to start tunnel: %w", err)
	}

	// Extract tunnel hostname for origin validation
	tunnelHost := extractTunnelHost(tunnel.URL)
	if tunnelHost == "" {
		_ = tunnel.Stop()
		return fmt.Errorf("failed to extract tunnel hostname from %s", tunnel.URL)
	}

	// 3. Start web server WITH tunnel host for origin validation
	fmt.Fprintf(os.Stderr, "🌐 Iniciando Nexus Web Server em %s:%d...\n", host, port)

	core, err := NewCore(CoreConfig{
		Host:       host,
		Port:       port,
		NoOpen:     true,
		Remote:     true,
		TunnelHost: tunnelHost,
	})
	if err != nil {
		_ = tunnel.Stop()
		return fmt.Errorf("failed to start Nexus Core: %w", err)
	}

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- core.Start(ctx)
	}()

	// Wait for server ready
	select {
	case <-core.Ready():
		fmt.Fprintf(os.Stderr, "✓ Nexus Web Server rodando em %s\n", core.URL())
	case err := <-serverErr:
		_ = tunnel.Stop()
		return fmt.Errorf("failed to start web server: %w", err)
	case <-time.After(10 * time.Second):
		_ = tunnel.Stop()
		return fmt.Errorf("timeout waiting for web server to start")
	}

	// 4. Wait for tunnel DNS propagation and connectivity (AFTER server is ready)
	fmt.Fprintf(os.Stderr, "%s\n", localization.T("tunnel.waitingDNS"))
	readyCtx, readyCancel := context.WithTimeout(ctx, tunnel.ReadinessTimeout())
	defer readyCancel()
	if err := tunnel.WaitForTunnel(readyCtx); err != nil {
		_ = tunnel.Stop()
		_ = core.Stop(context.Background())
		return fmt.Errorf("tunnel URL not reachable: %w", err)
	}
	fmt.Fprintf(os.Stderr, "%s\n", localization.T("tunnel.connected"))
	// CLI and Settings share the same registered tunnel generation.
	if err := core.AttachRemoteTunnel(tunnel); err != nil {
		_ = tunnel.Stop()
		_ = core.Stop(context.Background())
		return fmt.Errorf("failed to register tunnel for invitations: %w", err)
	}

	// 5. Print a fresh one-time invitation, valid for 15 minutes.
	remoteBootstrapURL, err := core.NewRemoteInvitationURL()
	if err != nil {
		_ = tunnel.Stop()
		_ = core.Stop(context.Background())
		return fmt.Errorf("failed to issue remote invitation: %w", err)
	}
	fmt.Fprintf(os.Stderr, "\n")
	// The box is fixed width, so each line is padded by rune count: translated
	// labels and URLs differ in length and must not break the frame.
	fmt.Fprintf(os.Stderr, "╔%s╗\n", strings.Repeat("═", 63))
	fmt.Fprintln(os.Stderr, tunnelBoxLine(localization.T("tunnel.publicURL"), tunnel.URL))
	fmt.Fprintln(os.Stderr, tunnelBoxLine(localization.T("tunnel.singleInvite"), remoteBootstrapURL))
	fmt.Fprintf(os.Stderr, "║  %-60s ║\n", localization.T("tunnel.expires"))
	fmt.Fprintf(os.Stderr, "╚%s╝\n", strings.Repeat("═", 63))
	fmt.Fprintf(os.Stderr, "\n%s\n", localization.T("tunnel.pressCtrlC"))

	// 5. Wait for Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	fmt.Fprintf(os.Stderr, "\nEncerrando tunnel...\n")

	// 6. Cleanup
	if err := tunnel.Stop(); err != nil {
		fmt.Fprintf(os.Stderr, "Aviso: erro ao parar tunnel: %v\n", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := core.Stop(shutdownCtx); err != nil {
		fmt.Fprintf(os.Stderr, "Aviso: erro ao parar servidor: %v\n", err)
	}

	fmt.Fprintf(os.Stderr, "✓ Encerrado.\n")
	return nil
}

func tunnelHelp() {
	p := progName()
	fmt.Fprintf(os.Stderr, `Nexus Tunnel — Acesso remoto via Cloudflare

USO:
  %s tunnel [flags]
  nexus tunnel provision  Preparar identidade local para cadastro administrativo (Windows)
  nexus tunnel identity   Exibir os dados públicos da identidade existente

.DESCRIÇÃO:
  Inicia o Nexus Web Server e cria um túnel público via Cloudflare,
  acessível de qualquer dispositivo. Por padrão usa o Quick Tunnel, que
  não requer conta, domínio ou configuração.

  O cloudflared é baixado automaticamente na primeira execução (~30MB).

FLAGS:
  --port, -p <port>    Porta do servidor local (padrão: %d)
  --host, -l <ip>      Endereço de escuta (padrão: 127.0.0.1)
  -h, --help           Mostrar esta ajuda

EXEMPLOS:
  %s tunnel
  %s tunnel --port 8080
  %s tunnel --port 3000

URL ESTÁVEL:
  Definindo NEXUS_TUNNEL_TOKEN e NEXUS_TUNNEL_HOSTNAME, o comando sobe um
  Named Tunnel e publica o hostname configurado, que é o mesmo a cada
  execução. Isso mantém válido um app instalado no celular. A porta local
  precisa ser fixa, porque a regra de ingress do dashboard aponta para um
  http://localhost:<porta> específico.

NOTAS:
  • Sem as duas variáveis, a URL pública é temporária e muda a cada execução
  • O token de autenticação do Nexus continua obrigatório
  • Ctrl+C encerra o tunnel e o servidor
`, p, web.DefaultPort, p, p, p)
}

// tunnelBoxLine renders one row of the fixed-width tunnel summary box.
func tunnelBoxLine(label, value string) string {
	content := []rune(label + " " + value)
	if len(content) > 60 {
		content = content[:57]
		content = append(content, '.', '.', '.')
	}
	return "║  " + string(content) + strings.Repeat(" ", 60-len(content)) + " ║"
}
