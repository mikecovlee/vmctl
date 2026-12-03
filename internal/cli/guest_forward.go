package cli

import (
	"github.com/spf13/cobra"
	"vmctl/internal/config"
	"vmctl/internal/vm"
)

func (o *options) guestForwardCommand() *cobra.Command {
	forward := &cobra.Command{Use: "guest-forward", Short: "Manage guest-to-target TCP exceptions (stop guest first)"}
	forward.AddCommand(&cobra.Command{Use: "list NAME", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		m, err := o.manager()
		if err != nil {
			return err
		}
		n, err := m.Network(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		return emit(cmd, n.GuestForwards)
	}})
	for _, action := range []string{"add", "remove"} {
		var rule config.GuestForward
		command := &cobra.Command{Use: action + " NAME", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
			m, err := o.manager()
			if err != nil {
				return err
			}
			change := vm.NetworkChange{}
			if action == "add" {
				change.AddGuest = &rule
			} else {
				change.RemoveGuest = &rule
			}
			return m.ChangeNetwork(cmd.Context(), args[0], change)
		}}
		command.Flags().StringVar(&rule.Address, "address", "10.0.2.250", "Virtual destination IPv4 seen by guest")
		command.Flags().IntVar(&rule.Port, "port", 0, "Virtual destination TCP port")
		if err := command.MarkFlagRequired("port"); err != nil {
			panic(err)
		}
		if action == "add" {
			command.Flags().StringVar(&rule.Target, "target", "127.0.0.1", "Target IPv4 reached by runtime")
			command.Flags().IntVar(&rule.TargetPort, "target-port", 0, "Target TCP port")
			if err := command.MarkFlagRequired("target-port"); err != nil {
				panic(err)
			}
		}
		forward.AddCommand(command)
	}
	return forward
}
