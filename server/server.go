package server

import (
	"context"
	"fmt"
	"github.com/henrikvtcodes/taildns/util"
	"github.com/henrikvtcodes/taildns/util/tailscale"
	"github.com/miekg/dns"
	"github.com/rs/zerolog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Server struct {
	tailscale *tailscale.Tailscale
	dnsWg     *sync.WaitGroup

	MachineRootDomain string
	MachineTtl        uint32
	CnameRootDomain   string
	CNameTtl          uint32
}

func NewServer(machineRoot, cnameRoot, tailscaleAuthKey string, machineTtl, cnameTtl uint32) (*Server, error) {
	// validate root domains
	if machineRoot == "" {
		return nil, fmt.Errorf("no machine root provided")
	}
	if cnameRoot == "" {
		return nil, fmt.Errorf("no cname root provided")
	}
	machineRoot = dns.Fqdn(machineRoot)
	cnameRoot = dns.Fqdn(cnameRoot)
	util.Logger.WithLevel(zerolog.InfoLevel).Msgf("Machine Root Domain: %s", machineRoot)
	util.Logger.WithLevel(zerolog.InfoLevel).Msgf("Cname Root Domain: %s", cnameRoot)

	// initialize server struct
	s := new(Server)
	s.tailscale = tailscale.NewTailscaleWatcher(tailscaleAuthKey)
	s.MachineRootDomain = machineRoot
	s.MachineTtl = machineTtl
	s.CnameRootDomain = cnameRoot
	s.CNameTtl = cnameTtl
	s.dnsWg = new(sync.WaitGroup)

	// Register the root domains with the serve mux.
	// dns server will NXDOMAIN if queries for domains other than these come in
	dns.DefaultServeMux.HandleFunc(machineRoot, s.HandleQuery)
	dns.DefaultServeMux.HandleFunc(cnameRoot, s.HandleQuery)

	return s, nil
}

func (srv *Server) Listen(listenAddrs []string) error {
	// Set up channel & context to run indefinitely & handle graceful shutdown
	// This is in fact copied from the go internal implementation of signals.NotifyContext, but I wanted to
	// be able to log out the specific signal that was received so yeah
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM, syscall.SIGABRT, syscall.SIGHUP)
	runCtx, runCancel := context.WithCancel(context.Background())
	defer runCancel()
	if runCtx.Err() == nil {
		go func() {
			select {
			case sig := <-sigs:
				if sig == os.Interrupt {
					println() // Moves the next log line below the ^C symbol in a terminal
				}
				util.Logger.Warn().Msgf("Signal %d (%s) received, stopping", sig, sig.String())
				runCancel()
			case <-runCtx.Done():
			}
		}()
	}

	// Start Tailscale IPN bus watcher
	if err := srv.tailscale.Start(runCtx); err != nil {
		util.Logger.Fatal().Err(err).Msg("Failed to start Tailscale IPN bus watcher")
	}

	// Start DNS listeners
	for _, listenAddr := range listenAddrs {
		util.Logger.Info().Msgf("Starting to listen on %s", listenAddr)
		go srv.servePlainDNS(runCtx, srv.dnsWg, "udp", listenAddr)
		go srv.servePlainDNS(runCtx, srv.dnsWg, "tcp", listenAddr)
	}

	// Await stop signals
	<-runCtx.Done()

	// Ensure everything gets cleaned up
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer stopCancel()

	// If the waitgroup completes before the timeout, cancel
	go func() {
		srv.dnsWg.Wait()
		stopCancel()
	}()

	<-stopCtx.Done()

	util.Logger.Info().Msg("Shutting down")

	return nil
}

func (srv *Server) servePlainDNS(ctx context.Context, wg *sync.WaitGroup, net string, address string) {
	ns := &dns.Server{
		Addr:          address,
		Net:           net,
		MaxTCPQueries: 2048,
		ReusePort:     true,
	}

	wg.Add(1)
	go func() {
		util.Logger.Info().Str("net", net).Str("addr", address).Msg("Starting DNS server")
		if nsErr := ns.ListenAndServe(); nsErr != nil {
			util.Logger.Err(nsErr).Str("net", net).Str("addr", address).Msg("Failed to start DNS server")
			return
		}
	}()

	<-ctx.Done()
	util.Logger.Info().Str("net", net).Str("addr", address).Msg("Stopping DNS server")
	defer wg.Done()

	stopCtx, stopCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer stopCancel()

	if err := ns.ShutdownContext(stopCtx); err != nil {
		util.Logger.Err(err).Str("net", net).Str("addr", address).Msg("Failed to shutdown DNS server")
		return
	}

	util.Logger.Info().Str("net", net).Str("addr", address).Msg("Stopped DNS server")
}

func (srv *Server) HandleQuery(w dns.ResponseWriter, req *dns.Msg) {
	q := req.Question[0]
	res := new(dns.Msg)

	log := util.Logger.With().Str("fqdn", q.Name).Str("type", dns.TypeToString[q.Qtype]).Str("local", w.LocalAddr().String()).Logger()

	switch q.Qtype {
	default:
		// Refuse queries that this server does not handle
		res.SetRcode(req, dns.RcodeNotImplemented)
		log.Warn().Msg("Ignoring query, invalid type")
	case dns.TypeCNAME:
		name, _ := strings.CutSuffix(dns.Fqdn(q.Name), "."+srv.CnameRootDomain)

		if cEntry, ok := srv.tailscale.FindCNameEntry(name); ok {
			var targetFqdns []string
			for _, targ := range cEntry.CNameTo {
				targetFqdns = append(targetFqdns, fmt.Sprintf("%s.%s", targ, srv.CnameRootDomain))
			}

			res.Answer = util.CnameRecordList(q.Name, targetFqdns, srv.CNameTtl)
			log.Info().Str("cname", name).Msg("Found answer")
		} else {
			res.SetRcode(req, dns.RcodeNameError)
			log.Warn().Str("cname", name).Msg("Could not find answer for CNAME")
		}

	case dns.TypeA, dns.TypeAAAA:
		name, _ := strings.CutSuffix(dns.Fqdn(q.Name), "."+srv.MachineRootDomain)

		if mEntry, ok := srv.tailscale.FindMachine(name); ok {
			switch q.Qtype {
			case dns.TypeA:
				res.Answer = util.ARecordList(q.Name, mEntry.ARecords, srv.MachineTtl)
			case dns.TypeAAAA:
				res.Answer = util.AAAARecordList(q.Name, mEntry.AAAARecords, srv.MachineTtl)
			}
			res.SetRcode(req, dns.RcodeSuccess)
			log.Info().Str("machine", name).Msg("Found answer")
		} else {
			res.SetRcode(req, dns.RcodeNameError)
			log.Warn().Str("machine", name).Msg("Could not find answer for Machine IP")
		}
	}

	res.Authoritative = true

	res.SetReply(req)
	err := w.WriteMsg(res)
	if err != nil {
		util.Logger.Err(err).Msgf("Failed to write response: %v", err)
	}

}
