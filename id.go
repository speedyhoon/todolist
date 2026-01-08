package todolist

import (
	"encoding/binary"
	"strconv"
)

type ID uint64

func (d ID) ToKey() (key []byte) {
	key = make([]byte, 8)
	binary.BigEndian.PutUint64(key, uint64(d))
	return
}

/*// Converts base36 string to []byte used for bolt maps.
func b36toBy(id string) ([]byte, error) {
	num, err := strconv.ParseUint(id, 36, 64)
	if err != nil {
		return []byte{}, err
	}
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, num)
	return b, nil
}*/

func (d ID) String() string {
	//return strconv.FormatUint(uint64(d), 36)
	return strconv.FormatUint(uint64(d), 62)
}

/*func nextID(bucket *bolt.Bucket) (string, []byte) {
	num, err := bucket.NextSequence()
	if err != nil {
		log.Println("Failed to get the next sequence number.", err)
	}
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, num)
	return strconv.FormatUint(num, 36), b
}*/
