# Hyper-V 用 PC

移行元の事実 ID と内容を保った記録です。確認方法と未確認事項は各項目に記載しています。

## F-27

貸し手が許可: 管理ホストの再起動等のメンテナンス時は、この PC の Hyper-V VM `Hyper-Proxmox` を退避先として使用してよい

## F-28

この PC を読み取って確認: Windows 11 Pro、i5-14600K、物理メモリ約 64 GiB。物理 NIC は有線 Realtek 2.5GbE が 1Gbps で接続中、Wi-Fi は未接続。有線の予備 NIC は確認できない

## F-29

Hyper-V を読み取って確認: `Hyper-Proxmox` は停止中、Generation 2、構成バージョン 12.0、10 vCPU、固定メモリ 8 GiB。VHDX は動的拡張で上限 64 GiB。仮想化拡張の公開は無効、Secure Boot は無効。NIC は `Default Switch`、VLAN は Untagged、MAC address spoofing は有効。外部仮想スイッチはない。ゲスト内の OS・Proxmox・既存用途・空き容量と、入れ子の VM の動作は、この読み取りでは確認していない。ゲスト内の確認は F-32

## F-32

`root@172.17.219.223` へ指定鍵で SSH 接続して読み取り: DMI は Microsoft Corporation / Virtual Machine、`lscpu` は i5-14600K / 10 vCPU / 物理アドレス幅46ビット / Hypervisor vendor Microsoft。Proxmox VE 9.2.21、実行カーネルは 7.0.14-25-pve。`vmx`・`arat` は `lscpu` の Flags に出ず、`/dev/kvm` は存在しない。入れ子の KVM ゲストの動作は未確認
