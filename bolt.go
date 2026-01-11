package todolist

import (
	"encoding/binary"
	"github.com/boltdb/bolt"
	"log"
	"path/filepath"
	"strconv"
	"time"
)

var (
	// Database connection.
	db *bolt.DB
)

// Database bucket (table) names.
func tblAutoInc() []byte  { return []byte{0} }
func tblProject() []byte  { return []byte{1} }
func tblComplete() []byte { return []byte{2} }

func startDB(dbPath string) {
	// Create database directory if needed.
	err := mkDir(filepath.Dir(dbPath))
	if err != nil {
		log.Fatal(err)
	}

	// Database save location.
	db, err = bolt.Open(dbPath, 0644, &bolt.Options{Timeout: time.Second * 8})
	if err != nil {
		log.Fatalln("Connection timeout. Unable to open", dbPath)
	}

	// Prepare database by creating all buckets (tables) needed. Otherwise, view (read only) transactions will fail.
	err = db.Update(func(tx *bolt.Tx) error {
		for name, bucketName := range map[string][]byte{
			"AutoInc":  tblAutoInc(),
			"Project":  tblProject(),
			"Complete": tblComplete(),
		} {
			_, err = tx.CreateBucketIfNotExists(bucketName)
			if err != nil {
				log.Printf("Unable to create table %s in database", name)
			}
		}
		return nil
	})
	if err != nil {
		log.Fatalln(err)
	}

	//tempInsert()

	/*p := Project{
		//ID:   5,
		Name: "Roller Blading",
	}
	id, err := insertDocument(tblProject, &p)
	inf.Println("id", id, "err", err)

	q, err2 := ProjectGet2(ID(id))
	inf.Println("err", err2, "project", q)

	if q != nil {
		inf.Println("id", q.ID, "Name", q.Name)
	}*/

}

func nextID(bucket *bolt.Bucket) (string, []byte) {
	num, err := bucket.NextSequence()
	if err != nil {
		log.Println("Failed to get the next sequence number.", err)
	}
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, num)
	return strconv.FormatUint(num, 36), b
}

// func insertDocument(tblName []byte, obj document) (b36 string, err error) {
func insertDocument(tblName []byte, obj serialize) (id uint64, err error) {
	//return b36, db.Update(func(tx *bolt.Tx) error {
	return id, db.Update(func(tx *bolt.Tx) error {
		//var bucket *bolt.Bucket
		//bucket, err = tx.CreateBucketIfNotExists(tblName)
		//if err != nil {
		//	return err
		//}

		bucket := tx.Bucket(tblName)

		//var id uint64
		id, err = bucket.NextSequence()
		if err != nil {
			return err
		}

		key := make([]byte, 8)
		binary.BigEndian.PutUint64(key, id)

		//var id []byte
		//b36, id = nextID(bucket)
		// Generate ID for the user.
		// This returns an error only if the Tx is closed or not writable.
		// That can't happen in an Update() call so I ignore the error check.

		//obj.id(b36)
		return bucket.Put(key, obj.MarshalJ())
	})
}

/*// getter checks if a bucket exists before executing the provided function myCall.
func getter(bucketName []byte, id uint64 /*, myCall func(*bolt.Bucket) error* /) (data []byte, _ error) {
	return data, db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(bucketName)
		if bucket == nil {
			return ErrTableMissing
			//return fmt.Errorf("bucket %q not found", bucketName)
		}

		key := make([]byte, 8)
		binary.BigEndian.PutUint64(key, id)
		data = bucket.Get(key)

		//return myCall(bucket)
		return nil
	})
}*/

/*func getDocument(bucketName []byte, ID string, result interface{}) error {
	byteID, err := b36toBy(ID)
	if err != nil {
		return err
	}

	return view(bucketName, func(bucket *bolt.Bucket) error {
		document := bucket.Get(byteID)
		if len(document) == 0 {
			return fmt.Errorf(eNoDocument, ID, document)
		}
		err = json.Unmarshal(document, &result)
		if err != nil {
			log.Printf("'%v' Query document unmarshaling failed: \n%q\n%#v\n", ID, document, err)
		}
		return err
	})
}*/

// getter2 checks if a bucket exists before executing the provided function myCall.
func getter2(bucketName []byte, id ID /*, myCall func(*bolt.Bucket) error*/, obj serialize) error { // (data []byte, _ error) {
	return /*data,*/ db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(bucketName)
		if bucket == nil {
			return ErrTableMissing
			//return fmt.Errorf("bucket %q not found", bucketName)
		}

		//key := make([]byte, 8)
		//binary.BigEndian.PutUint64(key, id)
		//data = bucket.Get(idToKey(id)) //key)
		data := bucket.Get(id.ToKey()) //key)
		if len(data) == 0 {
			return ErrNotFound
		}

		//return obj.UnmarshalJ(data)
		err := obj.UnmarshalJ(data)
		if err == nil {
			obj.setID(uint64(id))
		}
		//return myCall(bucket)
		//return nil
		return err
	})
}

/*// view checks if a bucket exists before executing the provided function myCall.
func view(bucketName []byte, myCall func(*bolt.Bucket) error) error {
	return db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket(bucketName)
		if bucket == nil {
			return fmt.Errorf("bucket %q not found", bucketName)
		}
		return myCall(bucket)
	})
}*/

/*func getDocument(bucketName []byte, id uint64, ID string, result interface{}) error {
	//byteID, err := b36toBy(ID)
	//if err != nil {
	//	return err
	//}

	//num, err := strconv.ParseUint(id, 36, 64)
	//if err != nil {
	//	return []byte{}, err
	//}
	key := make([]byte, 8)
	binary.BigEndian.PutUint64(key, id)
	//return b, nil

	return view(bucketName, func(bucket *bolt.Bucket) error {
		document := bucket.Get(key)
		if len(document) == 0 {
			return fmt.Errorf(eNoDocument, ID, document)
		}
		err = json.Unmarshal(document, &result)
		if err != nil {
			log.Printf("'%v' Query document unmarshaling failed: \n%q\n%#v\n", ID, document, err)
		}
		return err
	})
}*/
