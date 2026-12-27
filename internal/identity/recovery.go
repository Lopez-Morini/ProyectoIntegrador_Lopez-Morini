package identity

import "context"

func (s *Service) Reveal(ctx context.Context, p Proof, username string) (Secret, error) {
	actor, err := s.authorize(ctx, p)
	if err != nil {
		return Secret{}, err
	}
	target, err := s.repo.Lookup(ctx, username)
	if err != nil {
		return Secret{}, err
	}
	if target.ID == actor.ID || target.Role != "monitor" || s.vault == nil {
		return Secret{}, ErrDenied
	}
	value, err := s.vault.open(target.ID, target.Copy)
	if err != nil {
		return Secret{}, err
	}
	err = s.repo.Write(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor, target); err != nil {
			return err
		}
		return tx.Record(ctx, actor.ID, "password.reveal", s.now().UnixMilli())
	})
	if err != nil {
		return Secret{}, err
	}
	return value, nil
}

func (s *Service) Reset(ctx context.Context, p Proof, username string) (Secret, error) {
	actor, err := s.authorize(ctx, p)
	if err != nil {
		return Secret{}, err
	}
	target, err := s.repo.Lookup(ctx, username)
	if err != nil {
		return Secret{}, err
	}
	if target.ID == actor.ID {
		return Secret{}, ErrDenied
	}
	password := temporary()
	if err = s.replace(ctx, actor, target, password, true); err != nil {
		return Secret{}, err
	}
	return password, nil
}

// Rotate requiere cargar primero el archivo con la nueva clave activa y todas
// las anteriores. Si falla una copia no se confirma ninguna modificación.
func (s *Service) Rotate(ctx context.Context, p Proof) error {
	actor, err := s.authorize(ctx, p)
	if err != nil {
		return err
	}
	if s.vault == nil {
		return ErrVault
	}
	accounts, err := s.repo.Accounts(ctx)
	if err != nil {
		return err
	}
	copies := make([]Account, 0, len(accounts))
	for _, a := range accounts {
		if a.Role != "monitor" {
			continue
		}
		password, err := s.vault.open(a.ID, a.Copy)
		if err != nil {
			return err
		}
		a.Copy = s.vault.seal(a.ID, password)
		copies = append(copies, a)
	}
	return s.repo.Write(ctx, func(tx Tx) error {
		if err := recheck(ctx, tx, actor); err != nil {
			return err
		}
		current, err := tx.Accounts(ctx)
		if err != nil {
			return err
		}
		if len(current) != len(accounts) {
			return ErrConflict
		}
		for i, a := range current {
			if a != accounts[i] {
				return ErrConflict
			}
		}
		for _, a := range copies {
			if err = tx.Replace(ctx, a); err != nil {
				return err
			}
		}
		now := s.now().UnixMilli()
		if err = tx.RevokeAll(ctx, now); err != nil {
			return err
		}
		return tx.Record(ctx, actor.ID, "vault.rotate", now)
	})
}
