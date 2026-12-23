# greedy条件での最良要約候補の適用仕様

進捗管理のセクション14で得た最良候補を、再現可能な形で記録する。研究ハーネス上の研究候補であり、通常CLIの実装ではない。計時は未実施である。

## 適用順序

入力メッセージを次の順に変更する。入力側の3操作は互いに独立だが、`blocks-short-keys`は`diff_range`が存在しない場合にその内部キーを改名しないため、`diff_range`削除の後に適用する。

1. `message2`の要約指示に一文を追加する。
2. 各ファイルの各`change_blocks`要素から`diff_range`キーを削除する。
3. 各`agent_history_contexts`の各`final_responses`要素を先頭2文に制限する。
4. 入力JSONのキー名を短縮する。

## 1. 要約指示の追加

`message2`内の次の文字列を置換する。

置換前:

```
Prefer the changed behavior. Do not end with punctuation.
```

置換後:

```
Prefer the changed behavior. Cover all concrete changes in the summary, including added tests and documented verification or failure-handling steps when present. Do not end with punctuation.
```

この一文だけで参照事実3/3を達成する（3931トークン、基準比+22）。

## 2. `diff_range`削除

各ファイルの`change_blocks`に含まれる各ブロックオブジェクトから、`diff_range`キーとその値（`{"start_line":..., "end_line":...}`）を削除する。ブロック内の他のフィールドは保持する。単独では154トークン削減。

## 3. 履歴本文の先頭2文への制限

各`agent_history_contexts`要素の`final_responses`配列について、各文字列を`。`で文分割し、先頭2文だけを連結して保持する。2文以下なら全体を保持する。単独では526トークン削減。

この操作は履歴本文の情報を落とす。履歴の後半に重要な情報があるfixtureでは品質が落ちる可能性がある。

## 4. キー名短縮

入力JSONのキー名を次のように改名する。値と構造は保持する。

| 対象 | 変更前 | 変更後 |
|---|---|---|
| ファイル | `change_blocks` | `blocks` |
| ブロック | `diff_range`（手順2で削除済み） | `range` |
| ブロック | `agent_history_match_status` | `status` |
| ブロック | `agent_history_match_reasons` | `reasons` |
| ブロック | `agent_history_candidates` | `candidates` |
| 候補 | `context_ref` | `ref` |
| 範囲（`diff_range`が残る場合のみ） | `start_line` | `start` |
| 範囲（`diff_range`が残る場合のみ） | `end_line` | `end` |

単独では226トークン削減。`diff_range`削除と行番号キーの短縮が重なるため、組み合わせた削減量は単純加算にならない。

## 測定結果

temperature 0（greedy）、seed不使用、llama.cpp・LLGuidance、単一5ファイルfixture。

- 入力トークン: 3909→3079（基準比−830、21.2%削減）
- 出力トークン: 140
- 構造品質: Goldの分割・種別・破壊的変更の各3/3、validator受理
- 参照事実: テスト追加（F2/F4、F3/F5）、失敗時の確認（F1）、正規化修正（F3/F5）の3/3
- 再実行で同一出力。内容SHA-256: `c80a8f1f50bab91fbf868eb534aa4924ce07b4b45bfb07c74822c4b81196c97f`

出力JSON:

```json
{"commits": [{"file_ids": ["F2", "F4"], "type": "feat", "breaking": false, "scope": "widget_view", "summary": "期限日ツールチップ表示とテストの追加"}, {"file_ids": ["F1"], "type": "docs", "breaking": false, "scope": "README", "summary": "品質チェック手順と失敗時の確認方法を文書化"}, {"file_ids": ["F3", "F5"], "type": "fix", "breaking": false, "scope": "mail_norm", "summary": "メールID正規表現の修正とテストの追加"}]}
```

F3/F5の「メールID正規表現の修正」は実際の変更（正規表現の修正）に即しているが、`Message-ID正規化`より具体性は低い。

## 代替履歴変換: `hist-block-sentence-select`

Issue #198に従い、履歴本文を先頭2文の機械的切りではなく、文書ブロック選択と文単位の保持・削除で縮約する候補を追加した。適用順序は1・2・4を同じにし、手順3を`hist-block-sentence-select`に置き換える。

### 手順3（代替）: 文書ブロックと文単位の選択

各`agent_history_contexts`要素の`final_responses`配列について、次の順で処理する。

1. 応答をMarkdown相当のブロック（段落・リスト・見出し・コード）に分解する。未閉鎖のフェンスなど未対応構造は原文を維持する。
2. `files`の`new_path`/`old_path`・パス成分・`raw_diff`の追加・削除行から変更語彙を抽出する。`context_ref`候補があれば、その履歴に関連するファイルの語彙を優先する。
3. 変更語彙と一致する段落、または変更述語を含む段落を選ぶ。段落がなければリストブロックを選ぶ。安全に選べなければ原文を維持する。
4. 選んだブロック内の文を、バッククォートスパンを保護しつつ分割する。日本語の`。！？`、英語の`. ! ?`（後続空白・改行・末尾）で区切る。
5. 変更語彙・変更述語・否定・条件を含む文は保持する。先頭文ではなく、状態維持（「従来どおり」「維持されています」など）だけを述べる文は削除する。文を組み替えたり言い換えたりしない。

### 測定結果（C）

temperature 0（greedy）、seed不使用、llama.cpp・LLGuidance、単一5ファイルfixture。

- 入力トークン: 3079（B）→3143（+64、B比+2.1%）
- 出力トークン: 142
- 構造品質: Goldの分割・種別・破壊的変更の各3/3、validator受理
- 参照事実: テスト追加（F2/F4、F3/F5）、失敗時の確認（F1）、正規化修正（F3/F5）の3/3
- 再実行で同一出力

出力JSON:

```json
{"commits": [{"file_ids": ["F2", "F4"], "type": "feat", "breaking": false, "scope": "widget_view", "summary": "期限日ツールチップ表示とテストの追加"}, {"file_ids": ["F1"], "type": "docs", "breaking": false, "scope": "README", "summary": "品質チェック手順と失敗時の確認方法を文書化"}, {"file_ids": ["F3", "F5"], "type": "fix", "breaking": false, "scope": "mail_norm", "summary": "メッセージID正規化ロジックの修正とテスト追加"}]}
```

BのF3/F5が「メールID正規表現の修正とテストの追加」だったのに対し、Cは「メッセージID正規化ロジックの修正とテスト追加」となり、より変更内容に即した表現になった。

### 計時の推定

CはBより64トークン（+2.1%）多い。1トークンあたり約1.95ミリ秒のprefill速度から、prefill増加は約0.125秒と推定される。出力はBが140トークン、Cが142トークンで、decode増加は約0.075秒と推定される。合計でE2EはBに対して約+0.2秒の見込みである。ただしBとCを同じサーバーで直接ABBA比較していないため、この値は推定である。
