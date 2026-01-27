package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"services/lib/model"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/load"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/ssh"
)

func DoubleSHA256(content string) string {
	x1 := sha256.Sum256([]byte(content))
	x2 := sha256.Sum256(x1[:])
	return hex.EncodeToString(x2[:])
}

func calcRecordID(r model.RawRecord) string {
	dataJSON, _ := json.Marshal(r.Data)
	content := fmt.Sprintf("%s:%s:%s:%s:%s", r.Protocol, r.ProtocolHash, r.CreatedBy, r.CreatedAt, string(dataJSON))
	return DoubleSHA256(content)
}

type schemaInfo struct {
	ver, pkg, file, raw string
	hash                string
}

func calcProtocolID(id string, s *schemaInfo) string {
	canonicalBytes, err := format.Source([]byte(s.raw), format.Simplify())
	if err != nil {
		log.Fatalf("CUE formatting [%s] error: %v", id, err)
	}

	canonicalStr := string(canonicalBytes)
	content := fmt.Sprintf("%s:%s:%s:%s", s.pkg, id, s.ver, canonicalStr)
	return DoubleSHA256(content)
}

var cueValue cue.Value

func validate(ctx *cue.Context, typeName string, data any) {
	target := cueValue.LookupPath(cue.ParsePath(typeName))
	if !target.Exists() {
		log.Fatalf("Schema validation error: %s not found\n", typeName)
	}

	dataVal := ctx.Encode(data)
	unified := target.Unify(dataVal)

	if err := unified.Validate(cue.Final()); err != nil {
		log.Fatalf("Data invalid [%s]: %v", typeName, err)
	}
}

func calcMerkleRoot(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	if len(ids) == 1 {
		return ids[0]
	}

	var nextLevel []string
	for i := 0; i < len(ids); i += 2 {
		if i+1 < len(ids) {
			nextLevel = append(nextLevel, DoubleSHA256(ids[i]+ids[i+1]))
		} else {
			nextLevel = append(nextLevel, DoubleSHA256(ids[i]+ids[i]))
		}
	}
	return calcMerkleRoot(nextLevel)
}

func loadKeys(path string) (ed25519.PublicKey, ed25519.PrivateKey) {
	keyBytes, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Fail to read key file [%s]: %v", path, err)
	}
	key, err := ssh.ParseRawPrivateKey(keyBytes)
	if err != nil {
		log.Fatalf("Fail to parse key file [%s]: %v", path, err)
	}
	priv, ok := key.(*ed25519.PrivateKey)
	if !ok {
		log.Fatalf("Fail to parse key file [%s]: not ed25519 private key", path)
	}
	pub := priv.Public().(ed25519.PublicKey)
	return pub, *priv
}

func signData(priv ed25519.PrivateKey, data []byte) string {
	sig := ed25519.Sign(priv, data)
	return hex.EncodeToString(sig)
}

func main() {
	// init
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file")
	}
	rootPub, _ := loadKeys(os.Getenv("ROOT_MEMBER_KEY_PATH"))
	nodePub, nodePriv := loadKeys(os.Getenv("GENESIS_NODE_KEY_PATH"))

	cctx := cuecontext.New()
	now := time.Now().UTC().Format(time.RFC3339)
	genesisRecords := []model.Record{}
	path := os.Getenv("CUE_PATH")

	v := load.Instances([]string{os.Getenv("CUE_PATH")}, nil)
	cueValue = cctx.BuildInstance(v[0])
	if err := cueValue.Err(); err != nil {
		log.Fatalf("build instance error: %v", err)
	}

	schemas := map[string]*schemaInfo{
		"sys.protocol": {ver: "0.1.0", pkg: "system", file: path + "/sys_protocol_v1.cue"},
		"sys.record":   {ver: "0.1.0", pkg: "system", file: path + "/sys_record_v1.cue"},
		"sys.entity":   {ver: "0.1.0", pkg: "system", file: path + "/sys_entity_v1.cue"},
		"sys.member":   {ver: "0.1.0", pkg: "system", file: path + "/sys_member_v1.cue"},
		"sys.repo":     {ver: "0.1.0", pkg: "system", file: path + "/sys_repo_v1.cue"},
		"sys.block":    {ver: "0.1.0", pkg: "system", file: path + "/sys_block_v1.cue"},
		"sys.block-header": {
			ver: "0.1.0", pkg: "system", file: path + "/sys_blockheader_v1.cue",
		},
	}

	for id, s := range schemas {
		b, err := os.ReadFile(s.file)
		if err != nil {
			log.Fatalf("Fail to read schema file [%s]: %v", s.file, err)
		}
		s.raw = string(b)
		s.hash = calcProtocolID(id, s)
	}

	sysProtocolHash := schemas["sys.protocol"].hash
	log.Printf(">>> Root Protocol Hash (sys.protocol): %s\n", sysProtocolHash)

	for id, s := range schemas {
		data := model.Protocol{
			ID:           id,
			Version:      s.ver,
			Package:      s.pkg,
			Schema:       s.raw,
			Contributors: []string{"Root"},
		}
		validate(cctx, "#Protocol", data)

		raw := model.RawRecord{
			Protocol:     fmt.Sprintf("%s:%s", "sys.protocol", s.ver),
			ProtocolHash: sysProtocolHash,
			CreatedBy:    "Root",
			CreatedAt:    now,
			Data:         data,
		}

		genesisRecords = append(genesisRecords, model.Record{
			ID:        s.hash,
			RawRecord: raw,
		})
	}

	rootMember := model.Entity{
		PublicKey:    hex.EncodeToString(rootPub),
		Type:         "member",
		ProtocolHash: schemas["sys.member"].hash,
		Contributors: []string{"Root"},
	}
	validate(cctx, "#Member", rootMember)
	rawMember := model.RawRecord{
		Protocol:     "sys.member:0.1.0",
		ProtocolHash: schemas["sys.member"].hash,
		CreatedBy:    "Root",
		CreatedAt:    now,
		Data:         rootMember,
	}
	genesisRecords = append(genesisRecords, model.Record{
		ID:        calcRecordID(rawMember),
		RawRecord: rawMember,
	})

	genesisRepo := model.Entity{
		PublicKey:    hex.EncodeToString(nodePub),
		Type:         "repository",
		Contributors: []string{rootMember.PublicKey},
		// assets include all the genesis protocols
	}
	validate(cctx, "#Repository", genesisRepo)
	repoRaw := model.RawRecord{
		Protocol:     "sys.repo:0.1.0",
		ProtocolHash: schemas["sys.repo"].hash,
		CreatedBy:    rootMember.PublicKey,
		CreatedAt:    now,
		Data:         genesisRepo,
	}
	genesisRecords = append(genesisRecords, model.Record{
		ID:        calcRecordID(repoRaw),
		RawRecord: repoRaw,
	})

	var recordIDs []string
	for _, r := range genesisRecords {
		validate(cctx, "#Record", r)
		recordIDs = append(recordIDs, r.ID)
	}
	merkleRoot := calcMerkleRoot(recordIDs)

	header := model.BlockHeader{
		Hash:         merkleRoot,
		PreviousHash: "0",
		CreatedAt:    now,
		Packer:       genesisRepo.PublicKey,
	}

	headerBytes, _ := json.Marshal(header)
	header.Signature = signData(nodePriv, headerBytes)

	genesisBlock := model.Block{
		Header:  header,
		Records: genesisRecords,
	}
	validate(cctx, "#Block", genesisBlock)
	finalJSON, _ := json.MarshalIndent(genesisBlock, "", "  ")
	err := os.WriteFile("genesis_block.json", finalJSON, 0644)
	if err != nil {
		log.Fatalf("Failed to write genesis_block.json: %v", err)
	}
	log.Println("---")
	log.Printf("✅ Genesis Block generated successfully!\n")
	log.Printf("Block Hash (Merkle Root): %s\n", header.Hash)
	log.Printf("Packer Signature: %s\n", header.Signature)
	log.Printf("Total Records: %d\n", len(genesisRecords))
}
