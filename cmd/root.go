package cmd

import (
	"fmt"
	"github.com/henrikvtcodes/taildns/server"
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
			util.Logger.Debug().Msgf("(PRE-FORM) Overall root domain: %s", RootDomain)

			util.Logger.Debug().Msgf("(PRE-FORM) MachineRootDomain: %s - CnameRootDomain: %s", MachineRootDomain, CnameRootDomain)
			MachineRootDomain, CnameRootDomain = util.FormDomains(MachineRootDomain, CnameRootDomain, RootDomain)
			util.Logger.Debug().Msgf("(POST-FORM) MachineRootDomain: %s - CnameRootDomain: %s", MachineRootDomain, CnameRootDomain)

			taildns, err := server.NewServer(MachineRootDomain, CnameRootDomain, AuthKey, MachineTtl, CnameTtl)
			if err != nil {
				util.Logger.Fatal().Err(err).Msgf("Error initializing server")
			}

			if lErr := taildns.Listen(ListenAddrPorts); lErr != nil {
				util.Logger.Fatal().Err(lErr).Msgf("Error starting server")
			}
		},
	}

	MachineRootDomain string
	MachineTtl        uint32
	CnameRootDomain   string
	CnameTtl          uint32
	RootDomain        string
	AuthKey           string
	ListenAddrPorts   []string
)

func newRootCmd() *cobra.Command {
	rootCmd.PersistentFlags().StringVarP(&MachineRootDomain, "machine-root", "m", "", "The root domain for machine records (default <hostname>.ts.<root>")
	rootCmd.PersistentFlags().Uint32Var(&MachineTtl, "machine-ttl", 3600, "The TTL in seconds for machine records")
	rootCmd.PersistentFlags().StringVarP(&CnameRootDomain, "cname-root", "c", "", "The root domain for cname records (defaults to the root domain)")
	rootCmd.PersistentFlags().Uint32Var(&CnameTtl, "cname-ttl", 900, "The TTL in seconds for cname records")
	rootCmd.PersistentFlags().StringVarP(&RootDomain, "root", "r", "", "Default root domain")
	rootCmd.PersistentFlags().StringVarP(&AuthKey, "authkey", "k", "", "Tailscale Auth Key - if provided, the Tailscale API will be used for record information")
	rootCmd.PersistentFlags().StringSliceVarP(&ListenAddrPorts, "listen", "l", []string{"[::]:53", "0.0.0.0:53"}, "Listen addresses")
	return rootCmd
}

func Execute() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
