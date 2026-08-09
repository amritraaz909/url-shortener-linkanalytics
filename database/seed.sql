-- Sample data for local/manual testing only. Not part of the migration
-- chain (run by hand against a dev database, never in CI/prod).
--
-- Auto-generated rows use short numeric codes to mimic real base62(id)
-- output; custom-alias rows use human-chosen names. hit_count values are
-- arbitrary, just to exercise analytics queries.

INSERT INTO urls (code, original_url, is_custom_alias, hit_count) VALUES
    ('1',          'https://example.com/very/long/path/one',        FALSE, 42),
    ('2',          'https://example.com/another/long/path/here',    FALSE, 7),
    ('my-alias',   'https://example.com/custom/landing-page',       TRUE,  128),
    ('paytm-blog', 'https://paytm.com/blog/some-article-worth-reading', TRUE, 0)
ON CONFLICT DO NOTHING;
