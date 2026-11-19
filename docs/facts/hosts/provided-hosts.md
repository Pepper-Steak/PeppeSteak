# 提供ホスト

移行元の事実 ID と内容を保った記録です。確認方法と未確認事項は各項目に記載しています。

## F-06

提供ホスト1: OptiPlex 9020 / DDR3 32GB / ストレージ未指定。提供ホスト2: OptiPlex 3070 / DDR4 32GB / SSD 256GB。CPU は F-30

## F-30

指定の SSH 先で `lscpu` と DMI の機種名を読み取って確認: `ssh proxmox` は `root@10.98.38.2` に解決され、OptiPlex 3070 / i3-9300T / 4コア4スレッド。`root@192.168.11.87` は OptiPlex 9020 / i7-4790K / 4コア8スレッド。メモリとディスクの仕様は、この読み取りでは確認していない

## F-31

`root@192.168.11.86` を読み取って確認: i3-8100 / 4コア4スレッド。F-30 の2台とこのホストはすべて物理アドレス幅39ビット、Proxmox VE 9.2.21、`/dev/kvm` あり。3070 の実行カーネルは 7.0.14-23-pve、9020 と 8100 は 7.0.14-25-pve。既存 VM とホスト設定は変更していない

## F-33

`lscpu` の比較で、F-30・F-31 の物理3台すべてに `pclmulqdq`・`pcid`・`invpcid`・`erms`・`xsaveopt`・`fsgsbase`・`smep`・`rdrand`・`rdtscp`・`x2apic`・`tsc_deadline_timer`・`arat`・`pdpe1gb`・`vmx`・`ssbd`・`ibrs`・`ibpb`・`stibp`・`md_clear`・`flush_l1d` を確認。`adx`・`rdseed`・`smap`・`clflushopt`・`xsavec`・`xsaves`・`arch_capabilities` は 9020 に出ず、`rtm`・`hle` は3台とも出ない。この確認はホストの表示までで、ゲストへの公開・機能の利用・相互復元は #41

## F-34

貸し手の回答: PeppeSteak の機器に UPS はない

## F-36

貸し手の回答: 提供ホスト3台（9020・3070・8100）のディスクはすべて SSD。9020 の容量は未確認
