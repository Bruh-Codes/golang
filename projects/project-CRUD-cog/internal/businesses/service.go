package business

import "errors"

var ErrorBusinessAlreadyExists = errors.New("business already exists")
var ErrorBusinessDoesNotExist = errors.New("business does not exist")

func createBusiness(b Business) (Business, error) {
	_, exists := store[b.ID]

	if exists {
		return Business{}, ErrorBusinessAlreadyExists
	}

	store[b.ID] = b

	return b, nil

}

func updateBusiness(b Business) (Business, error) {
	business, exists := store[b.ID]

	if !exists {
		return Business{}, ErrorBusinessDoesNotExist
	}

	business.NAME = b.NAME

	return business, nil

}

func getBusiness(id string) (Business, error) {
	business, exists := store[id]

	if !exists {
		return Business{}, ErrorBusinessDoesNotExist
	}
	return business, nil

}

func deleteBusiness(id string) (Business, error) {
	business, exists := store[id]

	if !exists {
		return Business{}, errors.New("business does not exist")
	}
	delete(store, id)

	return business, nil

}
