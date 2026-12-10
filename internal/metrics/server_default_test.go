//go:build !manifest

package metrics_test

import "github.com/DATA-DOG/go-sqlmock"

func expectManifestCollectorQueries(sqlmock.Sqlmock) {}
