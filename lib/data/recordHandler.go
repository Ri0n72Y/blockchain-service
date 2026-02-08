package data

import (
	"context"
	"fmt"
	"os"
	"services/lib/model"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type BizProtocol struct {
	model.Protocol
	model.Meta
}

/**
 * <Dirty> read/write to mongo db
 */
func LoadRecordToMongo(ctx context.Context, db *mongo.Database, rec model.Record) error {
	coll := db.Collection(os.Getenv(envRecords))

	// collision check
	var exist model.Record
	filter := bson.M{"_id": rec.ID}
	res := coll.FindOne(ctx, filter)
	if res.Err() != mongo.ErrNoDocuments {
		err := res.Decode(exist)
		if err != nil {
			raw, err := res.Raw()
			return fmt.Errorf("Broken exist record: %v \nwith err: %v", raw, err)
		}
		if exist.Signature != rec.Signature {
			return fmt.Errorf("Exist record has different signature\nexist: %v\nrec: %v", exist, rec)
		}
		return ErrRecordExists
	}

	// handle protocol record
	protocol, _, _ := strings.Cut(rec.Protocol, ":")
	if protocol == os.Getenv(envProtocolID) {
		filter := bson.M{"protocolId": , "version": rec.Version}
		exist := coll.FindOne(ctx, filter)
		if exist.Err() != mongo.ErrNoDocuments {
			var existRec BizProtocol
			err := exist.Decode(existRec)
			if err != nil {
				res, err := exist.Raw()
				return fmt.Errorf("Broken exist record: %v \nwith err: %v", res, err)
			}

			return fmt.Errorf()
		}
		_, err := coll.InsertOne(ctx, rec)
		if err != nil {
			return err
		}
	}
	return nil
}
