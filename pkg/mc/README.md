# pkg/mc

本目錄是從 github.com/KonjacBot/go-mc v0.2.0(go-mc 的 fork,MIT 授權,見同目錄 LICENSE)收進來的協定基礎套件,
原始專案為 https://github.com/Tnze/go-mc 。收進來是為了不再依賴外部模組,行為與原來相同。

只收 minego 用到的:nbt、chat(含 sign)、level(含 block、biome、item)、data/entity、data/packetid、
data/lang(只有 en-us 與 zh-tw)、net(含 CFB8、packet)、yggdrasil/user、internal/generateutils。

與原版不同的地方:
- level/block 的狀態編號改查 states.go 的表(generator/states 由 block_states.nbt 與 blocks.go 產生),不再啟動時用反射解 nbt;ToStateID 換成 StateOf / StateOfOrZero。
- level/chunk.go 拿掉 save 套件的轉換(ChunkFromSave、ChunkToSave),minego 不讀寫存檔。
- 不收各套件的 generator 子目錄、net/queue、其餘語言檔。data/inventory、data/registryid、data/sound、save 與 save/region 是桌面端(konjac-bot)要的,原樣收進來(save 的測試與 testdata 沒帶)。
