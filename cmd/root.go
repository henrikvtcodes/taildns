package cmd

import (
	"fmt"
	"github.com/henrikvtcodes/taildns/util"
	"github.com/spf13/cobra"
	"os"
)

var (
	rootCmd = &cobra.Command{
		Use:                   "taildns",
		Short:                 "Automatically serve names from your Tailscale network",
		Long:                  `TailDNS: a Tailscale integrated dns server that automatically serves names from your Tailnet`,
		DisableFlagsInUseLine: true,
		SilenceUsage:          true,
		Run: func(cmd *cobra.Command, args []string) {
			util.Logger.Info().Msg("bonk")
		},
	}

	MachineRootDomain string
	CnameRootDomain   string

	SocketPath string
	configPath string
)

func newRootCmd() *cobra.Command {
	rootCmd.PersistentFlags().StringVarP(&SocketPath, "socket", "s", "/run/tungsten/tungsten.sock", "Path to the socket for daemon communication")
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "./example.pkl", "Path to the configuration file")
	return rootCmd
}

func Execute() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
