package user

func createUser(u User) {
	v := u
	store[u.Id] = (v)
}

func getUserById(id string) (User, bool) {
	u, ok := store[id]

	return u, ok
}

func getAllUser() []User {
	users := []User{}

	for _, u := range store {
		users = append(users, u)
	}
	return users
}

func deleteUser(id string) {
	delete(store, id)
}

func updateUser(id string, newData User) (User, bool) {
	_, exists := store[id]

	if !exists {
		return User{}, false
	}
	newData.Id = id
	store[id] = newData

	return newData, true

}
