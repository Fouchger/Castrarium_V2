// Ported from Seerr's server/lib/permissions.ts (MIT): the full Permission
// bitmask enum and its hasPermission helper, same numeric values. Most bits
// don't gate anything yet (Requests, Issues, Blocklist, etc. are later
// phases) - they exist now so adding those phases later doesn't require a
// breaking renumber of permissions already stored on users. Only ADMIN and
// MANAGE_USERS are actually enforced today, in internal/api/middleware.go.
package permission

// Permission is a bitmask of granted capabilities, stored on user.User as
// an int64.
type Permission int64

const (
	None               Permission = 0
	Admin              Permission = 2
	ManageSettings     Permission = 4
	ManageUsers        Permission = 8
	ManageRequests     Permission = 16
	Request            Permission = 32
	Vote               Permission = 64
	AutoApprove        Permission = 128
	AutoApproveMovie   Permission = 256
	AutoApproveTV      Permission = 512
	Request4K          Permission = 1024
	Request4KMovie     Permission = 2048
	Request4KTV        Permission = 4096
	RequestAdvanced    Permission = 8192
	RequestView        Permission = 16384
	AutoApprove4K      Permission = 32768
	AutoApprove4KMovie Permission = 65536
	AutoApprove4KTV    Permission = 131072
	RequestMovie       Permission = 262144
	RequestTV          Permission = 524288
	ManageIssues       Permission = 1048576
	ViewIssues         Permission = 2097152
	CreateIssues       Permission = 4194304
	AutoRequest        Permission = 8388608
	AutoRequestMovie   Permission = 16777216
	AutoRequestTV      Permission = 33554432
	RecentView         Permission = 67108864
	WatchlistView      Permission = 134217728
	ManageBlocklist    Permission = 268435456
	ViewBlocklist      Permission = 1073741824
)

// Has reports whether value grants perm. A value carrying Admin always
// passes, regardless of perm, mirroring Seerr's hasPermission.
func Has(value int64, perm int64) bool {
	if value&int64(Admin) != 0 {
		return true
	}
	return value&perm != 0
}
