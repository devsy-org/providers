package msb

func guestUser(user string) string {
	if user == rootUser {
		return "0"
	}
	return user
}
