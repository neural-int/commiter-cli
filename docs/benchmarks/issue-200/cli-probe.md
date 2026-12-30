# 通常CLIの予備計測

2件とも計画生成に失敗し、HEADは変わらなかった。成功時のTATと分割精度は未測定。internal/planning/three_phase.go の上限は4ファイル、生成サイクルは120秒。残り12件は対象外。#193 の試験用llama.cppは通常CLIで無効。

|ケース|終了までの秒数|Git前処理ms|構文解析ms|終了|
|---|---:|---:|---:|---|
|T03S|122.535|349.63|41.65|5 llm_error|
|K03M|122.013|315.11|41.32|5 llm_error|

各1回。保存済みHEADに一致するローカル複製からoriginを外し、source/1.patchを適用した。両方とも履歴の照合結果は no_related_evidence。Go CLIを9f66f631からビルドし、次のプロセスの起動から終了まで単調時計で測った。

```
commiter --no-push --no-confirm-commit --model mlx-community/gemma-4-E4B-it-4bit --record-metrics
```

既存MLX helperのSHA256は 1f567704b8b0f7ed7aeb4f623480a7ca6494ca5d1bdcf8a248bce04c64073115。ビルド元は未確認。T03Sではdefault.profrawが発生したためK03MはLLVM_PROFILE_FILEを複製外に指定した。時間は制限到達と整合するが、失敗した段階は不明。次は同一リビジョンのRelease helperで疎通を確認し、ロード・各生成段階を区別する。
