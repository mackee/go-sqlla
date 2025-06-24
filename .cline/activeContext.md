# go-sqlla アクティブコンテキスト

## 現在の作業の焦点

現在の作業の焦点は、go-sqllaのREADME.md刷新と、docs/examples以下のサンプル・テストコードの拡充・精査です。  
特に、実際に動作するORMスタイルのINSERT/UPDATE/DELETEサンプルの整備と、共通ユーティリティの活用によるテストの標準化に注力しています。

## 最近の変更

- docs/examples/basic/delete ディレクトリのDELETEサンプルについて、テストコード・APIスタイルを最新の推奨形に修正。
  - すべてのDB操作をExecContext/QueryRowContext/SingleContext等のコンテキスト付きAPIに統一。
  - SQL生成はToSql()で明示的に行い、SQL文・引数を明示的に渡す形に修正。
  - 削除後の存在確認はerrors.Is(..., sql.ErrNoRows)で厳密に判定。
  - ORMスタイルの削除はDeleteContextを利用。
  - 必要なimport（database/sql, errors）を追加。
- Goのエラーハンドリングは、可能な限り one-line スタイル（`if err := ...; err != nil { ... }`）を徹底するルールを追加。

- docs/examples/basic/insert ディレクトリに、table_definitionの構成を参考にしたINSERTサンプル(main.go, main_test.go, README.md, go.mod, users.gen.go, schema.sql)を新規作成。
- main_test.goでは、ToSqlパターン・ExecContextパターンの両方で型安全なINSERT操作のテストを実装。
- テスト用DBセットアップ・クリーンアップ処理をdocs/examples/utilsパッケージの共通関数（SetupTestSQLiteDB）にリファクタし、テストコードの重複を排除。
- go.mod, go.work, replace指定をtable_definitionと揃え、依存解決・importパスの不整合を解消。
- テストは go test で正常にパスすることを確認済み。
- docs/examples/basic/update ディレクトリに、insertサンプルをベースにしたUPDATEサンプルを新規作成し、update用にパッケージ名・import・go.mod・go.workを修正。
- main_test.goでは、以下のUPDATEテストを実装し、全て go test で正常にパスすることを確認済み。
  - ① ToSqlパターン: 挿入→Updateクエリ→Selectで更新内容を検証
  - ② ORMスタイル: InsertをExecContextで行い、返却されたrow objectのUpdate()メソッド＋ExecContextでUPDATEを実行し、更新内容を検証
- ORMスタイルのUpdateでは、row objectのUpdate()メソッドを使うことでPKが自動でWHERE条件に入り、Setメソッドのみで更新内容を指定できることを確認。
- コード生成ファイル（users.gen.go）は go generate で再生成し、updateパッケージ用に正しく生成されることを確認。
- docs/examples/basic/insert/main_test.go にバルクインサートのテストケース (`TestBulkInsertUsers`) を追加。
  - `BulkInsert().Append()` を使用して複数のインサートクエリを追加する形式で実装。
  - カウント取得は `SetColumns("COUNT(*)")` と `QueryRowContext` を使用。
  - Where句の指定は `<カラム名>` メソッドを使用。
  - テストは go test で正常にパスすることを確認済み。

## 次のステップ

1. **docs/examples以下の他サンプル（update, delete, select等）の拡充・リファクタ**: insertと同様にutilsパッケージを活用し、テストの標準化・重複排除を進める。
2. **README.mdのINSERT/UPDATE/DELETEサンプルの刷新**: 実際に動作するORMスタイルのサンプルに差し替える。
3. **サンプルコード構造・テンプレートの整備**: docs/examplesディレクトリ構造と共通テンプレートを作成。
4. **プラグイン・DB固有機能サンプルの追加**: 各プラグインやDB固有機能の実例・テストを追加。
5. **ドキュメントの充実**: サンプルコード・テストの充実内容をREADME.mdや各サンプルREADMEに反映。

## 現在のプロジェクトの状態

- INSERTサンプル（insertディレクトリ）は、単一インサートとバルクインサートの両方のテストを含み、共通ユーティリティ利用・テスト網羅・依存整備・README完備の状態で完成。
- 他の基本操作サンプル（update, delete, select等）は今後同様に整備予定。

## 追加の注意・TODO（2025/5/6）

- サンプルのテストは必ず go test で動作確認し、utilsパッケージを活用すること。
- go.mod, go.work, replace指定はtable_definitionと揃えること。
- README.mdのサンプルは必ず実際に動作するものに刷新すること。
- UPDATEサンプルでは、通常のSQLビルダーパターンとORMスタイル（ExecContext＋row objectのUpdateメソッド）の両方のテストを実装・検証すること。
- ORMスタイルのUpdateでは、PK自動WHERE・Setメソッドのみで更新内容指定・ExecContextで確定、というgo-sqllaの特徴的な使い方を明示すること。
