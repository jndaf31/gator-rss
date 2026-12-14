package main

import (
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < len(login.args) {
		return fmt.Errorf("expected %v arguments (%+v)", len(login.args), login.args)
	}

	err := s.configPtr.SetUser(cmd.args[0])
	if err != nil {
		return err
	}
	fmt.Printf("User has been set to '%v'\n", cmd.args[0])
	return nil
}
