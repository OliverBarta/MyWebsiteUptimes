CREATE TABLE sites_to_monitor (
  id SERIAL PRIMARY KEY,
  url TEXT NOT NULL,
  interval_seconds INT NOT NULL DEFAULT 60
);
INSERT INTO sites_to_monitor (url) VALUES ('https://oliverbarta.github.io/MyWebsiteUptimes/');