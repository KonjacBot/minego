#!/usr/bin/env bash
# 把 konjac-bot(或任何用 go-mc 的專案)的 import 從
#   github.com/KonjacBot/go-mc/X
# 改成
#   github.com/KonjacBot/minego/v2/pkg/mc/X
#
# 用法:tools/migrate-konjac.sh [目錄,預設目前目錄]
# 只改 .go 檔(跳過 .git、vendor、node_modules、target),改完對動過的檔案跑 gofmt -w
# (import 的字母順序會變),最後列出 minego 沒有收進來的套件,要手動處理。
# go.mod 不會動:改完請自己把 github.com/KonjacBot/go-mc 的 require/replace 拿掉,
# 並把 github.com/KonjacBot/minego/v2 升到含 pkg/mc 的版本,再跑 go mod tidy。
set -euo pipefail

root="${1:-.}"
old='github.com/KonjacBot/go-mc'
new='github.com/KonjacBot/minego/v2/pkg/mc'

files=$(grep -rl --include='*.go' \
  --exclude-dir=.git --exclude-dir=vendor --exclude-dir=node_modules --exclude-dir=target \
  "$old" "$root" || true)

if [ -z "$files" ]; then
  echo "沒有檔案 import $old"
  exit 0
fi

# 只換「"github.com/KonjacBot/go-mc/」這種 import 路徑;前面的引號用來避開註解與別的字串
echo "$files" | while IFS= read -r f; do
  sed -i "s#\"$old/#\"$new/#g" "$f"
done

if command -v gofmt >/dev/null 2>&1; then
  echo "$files" | while IFS= read -r f; do gofmt -w "$f"; done
fi

echo "已改寫 $(echo "$files" | wc -l | tr -d ' ') 個檔案"

# minego 只收了這些;其餘(net/queue、其他語言、yggdrasil 根套件的登入函式)不在,用到的要自己處理
supported='^(nbt|chat|chat/sign|level|level/block|level/biome|level/item|data/entity|data/packetid|data/lang/en-us|data/lang/zh-tw|data/inventory|data/registryid|data/sound|save|save/region|net|net/CFB8|net/packet|yggdrasil/user)$'
missing=$(echo "$files" | xargs grep -h "\"$new/" \
  | sed -E "s#.*\"$new/([^\"]*)\".*#\1#" | sort -u | grep -Ev "$supported" || true)
if [ -n "$missing" ]; then
  echo "下列套件 minego/pkg/mc 沒有,請手動處理:"
  echo "$missing"
  exit 1
fi

# 舊路徑還有殘留(go.mod 以外)就提醒
if grep -rIn --include='*.go' --exclude-dir=.git "$old" "$root" >/dev/null 2>&1; then
  echo "仍有檔案提到 $old:"
  grep -rIn --include='*.go' --exclude-dir=.git "$old" "$root" || true
fi
