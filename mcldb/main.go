package main

import (
	"encoding/binary"
	"fmt"
	"log"

	"github.com/df-mc/goleveldb/leveldb"
	"github.com/df-mc/goleveldb/leveldb/opt"
)

func main() {
	// --- 設定: ワールドの db フォルダへのパス ---
	dbPath := "/home/fiveseg/ダウンロード/miuti/db"

	// 統合版のZlib圧縮設定を有効にしてDBを開く
	db, err := leveldb.OpenFile(dbPath, &opt.Options{
		Compression: opt.DefaultCompression,
	})
	if err != nil {
		log.Fatalf("DBを開けませんでした: %v", err)
	}
	defer db.Close()

	fmt.Println("スキャンを開始します...")

	batch := new(leveldb.Batch)
	iter := db.NewIterator(nil, nil)
	count := 0

	for iter.Next() {
		key := iter.Key()
		
		// エンドディメンションの判定ロジック
		// キー長: 13 (チャンク) または 14 (サブチャンク)
		// オフセット8からの4バイトが 2 (Little Endian)
		isEnd := false
		if len(key) == 13 || len(key) == 14 {
			dimID := binary.LittleEndian.Uint32(key[8:12])
			if dimID == 2 {
				isEnd = true
			}
		}

		if isEnd {
			batch.Delete(key)
			count++
		}
	}
	iter.Release()

	if count > 0 {
		fmt.Printf("%d 個のエンドデータを削除中...\n", count)
		err = db.Write(batch, nil)
		if err != nil {
			log.Fatalf("書き込みエラー: %v", err)
		}
		// fmt.Println(batch)
		fmt.Println("エンドディメンションの削除が完了しました！")
	} else {
		fmt.Println("削除対象のデータは見つかりませんでした。")
	}
}