undefined
func (s *sessionStore) getWebhookConfig(ctx context.Context) (webhookConfig, error) {
	var cfg webhookConfig
	var enabled int
	err := s.db.QueryRowContext(ctx, `SELECT enabled, url, secret FROM webhook_config WHERE id = 1`).Scan(&enabled, &cfg.URL, &cfg.Secret)
	if errors.Is(err, sql.ErrNoRows) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	cfg.Enabled = enabled != 0
	return cfg, nil
}

func (s *sessionStore) saveWebhookConfig(ctx context.Context, cfg webhookConfig) error {
	enabled := 0
	if cfg.Enabled {
		enabled = 1
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO webhook_config (id, enabled, url, secret)
		VALUES (1, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET enabled = excluded.enabled, url = excluded.url, secret = excluded.secret`,
		enabled, cfg.URL, cfg.Secret)
	return err
}
