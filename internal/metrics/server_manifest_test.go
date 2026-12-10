//go:build manifest

package metrics_test

import (
	"github.com/DATA-DOG/go-sqlmock"

	"github.com/manifest-network/yaci/internal/metrics/collectors"
)

func expectManifestCollectorQueries(mock sqlmock.Sqlmock) {
	mock.ExpectQuery(collectors.AddressesQuery).
		WillReturnRows(sqlmock.NewRows([]string{"to_address"}).AddRow("vesting-account"))
	mock.ExpectQuery(collectors.AddressMessagesQuery).WithArgs("vesting-account").
		WillReturnRows(sqlmock.NewRows([]string{"start_time", "vesting_periods"}))
	mock.ExpectQuery(collectors.TotalPayoutBurnQuery).
		WillReturnRows(sqlmock.NewRows([]string{"total_payout_umfx", "total_burned_umfx"}).AddRow(100, 25))
	mock.ExpectQuery(collectors.TotalPwrMintBurnAmountQuery).
		WillReturnRows(sqlmock.NewRows([]string{"total_pwr_minted", "total_pwr_burned"}).AddRow(40, 5))
}
