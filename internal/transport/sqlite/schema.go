// Package sqlite stores orders, trips, trucks and the money around them.
package sqlite

import "flintsoftware.vn/flint-logistics/internal/platform/database"

var Migrations = []database.Migration{database.SQL(`
	CREATE TABLE lg_customers (
		id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL, contact TEXT NOT NULL DEFAULT '', phone TEXT NOT NULL DEFAULT '', place_id TEXT NOT NULL DEFAULT '', address TEXT NOT NULL DEFAULT '',
		tax_code TEXT NOT NULL DEFAULT '', term_days INTEGER NOT NULL DEFAULT 0, opening INTEGER NOT NULL DEFAULT 0, active INTEGER NOT NULL DEFAULT 1, note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE TABLE lg_rates (
		id TEXT PRIMARY KEY, customer_id TEXT NOT NULL DEFAULT '', from_id TEXT NOT NULL, to_id TEXT NOT NULL, kind TEXT NOT NULL DEFAULT '', unit TEXT NOT NULL CHECK (unit IN ('trip','ton','m3')),
		price INTEGER NOT NULL, least INTEGER NOT NULL DEFAULT 0, created_at TEXT NOT NULL);
	CREATE UNIQUE INDEX lg_rates_road ON lg_rates(customer_id, from_id, to_id, kind);
	CREATE TABLE lg_drivers (
		id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL, phone TEXT NOT NULL DEFAULT '', licence TEXT NOT NULL DEFAULT '', licence_until TEXT NOT NULL DEFAULT '',
		user_id TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1, note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE UNIQUE INDEX lg_drivers_user ON lg_drivers(user_id) WHERE user_id<>'';
	CREATE TABLE lg_trucks (
		id TEXT PRIMARY KEY, plate TEXT NOT NULL UNIQUE COLLATE NOCASE, kind TEXT NOT NULL, model TEXT NOT NULL DEFAULT '', payload REAL NOT NULL DEFAULT 0, volume REAL NOT NULL DEFAULT 0, partner TEXT NOT NULL DEFAULT '', phone TEXT NOT NULL DEFAULT '',
		driver_id TEXT NOT NULL DEFAULT '', fuel REAL NOT NULL DEFAULT 0, odometer INTEGER NOT NULL DEFAULT 0, service_km INTEGER NOT NULL DEFAULT 0, serviced_at INTEGER NOT NULL DEFAULT 0,
		inspection TEXT NOT NULL DEFAULT '', insurance TEXT NOT NULL DEFAULT '', permit TEXT NOT NULL DEFAULT '', place_id TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1, note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE TABLE lg_trips (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, status TEXT NOT NULL CHECK (status IN ('ready','running','done','cancelled')), truck_id TEXT NOT NULL REFERENCES lg_trucks(id), driver_id TEXT NOT NULL DEFAULT '', second_id TEXT NOT NULL DEFAULT '',
		driver_txt TEXT NOT NULL DEFAULT '', from_id TEXT NOT NULL, start_at TEXT NOT NULL, end_at TEXT NOT NULL, started_at TEXT, ended_at TEXT, km REAL NOT NULL DEFAULT 0, empty_km REAL NOT NULL DEFAULT 0, km_from INTEGER NOT NULL DEFAULT 0, km_to INTEGER NOT NULL DEFAULT 0,
		advance INTEGER NOT NULL DEFAULT 0, pay INTEGER NOT NULL DEFAULT 0, hire INTEGER NOT NULL DEFAULT 0, settled_at TEXT, lat REAL NOT NULL DEFAULT 0, lng REAL NOT NULL DEFAULT 0, seen_at TEXT NOT NULL DEFAULT '',
		note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, rev INTEGER NOT NULL DEFAULT 1);
	CREATE INDEX lg_trips_truck ON lg_trips(truck_id, start_at);
	CREATE INDEX lg_trips_status ON lg_trips(status, start_at);
	CREATE TABLE lg_bills (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, customer_id TEXT NOT NULL REFERENCES lg_customers(id), from_day TEXT NOT NULL, to_day TEXT NOT NULL, orders INTEGER NOT NULL, freight INTEGER NOT NULL, tax_rate REAL NOT NULL, tax INTEGER NOT NULL,
		cod INTEGER NOT NULL, total INTEGER NOT NULL, due_day TEXT NOT NULL, note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, cancelled_at TEXT);
	CREATE TABLE lg_orders (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, code TEXT NOT NULL UNIQUE, status TEXT NOT NULL CHECK (status IN ('waiting','planned','moving','delivered','cancelled')), customer_id TEXT NOT NULL REFERENCES lg_customers(id),
		goods TEXT NOT NULL, packages TEXT NOT NULL DEFAULT '', weight REAL NOT NULL DEFAULT 0, volume REAL NOT NULL DEFAULT 0, from_id TEXT NOT NULL, from_address TEXT NOT NULL DEFAULT '', from_contact TEXT NOT NULL DEFAULT '', from_phone TEXT NOT NULL DEFAULT '',
		to_id TEXT NOT NULL, to_address TEXT NOT NULL DEFAULT '', to_contact TEXT NOT NULL DEFAULT '', to_phone TEXT NOT NULL DEFAULT '', pickup_at TEXT NOT NULL, deliver_by TEXT NOT NULL, price INTEGER NOT NULL DEFAULT 0, extra INTEGER NOT NULL DEFAULT 0,
		extra_note TEXT NOT NULL DEFAULT '', cod INTEGER NOT NULL DEFAULT 0, papers INTEGER NOT NULL DEFAULT 1, trip_id TEXT NOT NULL DEFAULT '', loaded_at TEXT, delivered_at TEXT, receiver TEXT NOT NULL DEFAULT '', collected INTEGER NOT NULL DEFAULT 0,
		papers_at TEXT, bill_id TEXT NOT NULL DEFAULT '', trouble TEXT NOT NULL DEFAULT '', reason TEXT NOT NULL DEFAULT '', note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, rev INTEGER NOT NULL DEFAULT 1);
	CREATE INDEX lg_orders_status ON lg_orders(status, pickup_at);
	CREATE INDEX lg_orders_trip ON lg_orders(trip_id);
	CREATE INDEX lg_orders_customer ON lg_orders(customer_id, bill_id);
	CREATE TABLE lg_stops (
		id TEXT PRIMARY KEY, trip_id TEXT NOT NULL REFERENCES lg_trips(id), seq INTEGER NOT NULL, order_id TEXT NOT NULL REFERENCES lg_orders(id), kind TEXT NOT NULL CHECK (kind IN ('pick','drop')), place_id TEXT NOT NULL, address TEXT NOT NULL DEFAULT '',
		km REAL NOT NULL DEFAULT 0, planned_at TEXT NOT NULL, arrived_at TEXT, done_at TEXT);
	CREATE INDEX lg_stops_trip ON lg_stops(trip_id, seq);
	CREATE TABLE lg_costs (
		id TEXT PRIMARY KEY, trip_id TEXT NOT NULL DEFAULT '', truck_id TEXT NOT NULL REFERENCES lg_trucks(id), kind TEXT NOT NULL, amount INTEGER NOT NULL, litres REAL NOT NULL DEFAULT 0, by_driver INTEGER NOT NULL DEFAULT 0, at TEXT NOT NULL,
		note TEXT NOT NULL DEFAULT '', by TEXT NOT NULL DEFAULT '');
	CREATE INDEX lg_costs_trip ON lg_costs(trip_id);
	CREATE TABLE lg_receipts (
		id TEXT PRIMARY KEY, number TEXT NOT NULL UNIQUE, customer_id TEXT NOT NULL REFERENCES lg_customers(id), bill_id TEXT NOT NULL DEFAULT '', amount INTEGER NOT NULL, method TEXT NOT NULL, at TEXT NOT NULL, note TEXT NOT NULL DEFAULT '', cancelled_at TEXT);
	CREATE INDEX lg_receipts_customer ON lg_receipts(customer_id);
	CREATE TABLE lg_events (id TEXT PRIMARY KEY, trip_id TEXT NOT NULL DEFAULT '', order_id TEXT NOT NULL DEFAULT '', at TEXT NOT NULL, kind TEXT NOT NULL, text TEXT NOT NULL DEFAULT '', by TEXT NOT NULL DEFAULT '');
	CREATE INDEX lg_events_trip ON lg_events(trip_id, at);
	CREATE INDEX lg_events_order ON lg_events(order_id, at);
	CREATE TABLE lg_proofs (id TEXT PRIMARY KEY, order_id TEXT NOT NULL REFERENCES lg_orders(id), kind TEXT NOT NULL CHECK (kind IN ('photo','sign')), data TEXT NOT NULL, at TEXT NOT NULL);
	CREATE INDEX lg_proofs_order ON lg_proofs(order_id);`)}

// Tables in the order they can be emptied for the demo.
var Tables = []string{"lg_proofs", "lg_events", "lg_receipts", "lg_costs", "lg_stops", "lg_orders", "lg_bills", "lg_trips", "lg_trucks", "lg_drivers", "lg_rates", "lg_customers"}
