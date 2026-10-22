# 首期低层导入来源（2026-10-22）

从只读V2 f3633f9导入归档/格式/客户端资源生产代码及固定运行库，不导入service、mapdoc、terrain.Loader或nativerender。Go包只替换模块路径；runtime_files.go另把持久资源目录名改为terrain-studio-kaiju-v3-runtime。此为源码导入记录，尚未测试或构建。

Kaiju/libs由根独立固定，非复制V2可变工作树。Go模块为terrainstudiokaijuv3；go.sum初始沿用源校验记录，依赖实现闭合后可tidy。编译工具及其路径从环境动态发现。

运行库从EXE邻接bin候选目录释放，是持久运行资源；日志/诊断/运行scratch写tmp。四DLL及原文许可保持完整原字节，首次释放/修复仍需EXE所在bin目录可写；内嵌loader不替代设备驱动。

| 导入路径 | 源SHA256 | 导入SHA256 | 字节 |
|---|---|---|---:|
| `internal/mpq/archive.go` | `63d3ede76126ae8e7a7f3cc3fc193abe5b19421fde12916483eec8562c2f5806` | `4c6b0ff0b24e04082ab9727dc1d3df68cc48d9f3230a5ab42cf5f421e2a1de22` | 12743 |
| `internal/mpq/came.go` | `0ca9999cc84fdfe74f55e15048093b1b5d66399ec0172d406b8d67cfaa6fc907` | `0ca9999cc84fdfe74f55e15048093b1b5d66399ec0172d406b8d67cfaa6fc907` | 3733 |
| `internal/mpq/capacity.go` | `dc8f85a0152dd8bfd624415d041f1f0c8327b7e17e462554e4eefbeb6d04b95f` | `06e9c29cf836e8b54ea8e1545f12d0bada17f4db1efe655d6cb4e381487116db` | 2613 |
| `internal/mpq/directory_coverage.go` | `f74dfc32d32d0d2b525e60295365d50f00d6652b6da4993420c769977fed4a13` | `f74dfc32d32d0d2b525e60295365d50f00d6652b6da4993420c769977fed4a13` | 1641 |
| `internal/mpq/directory.go` | `1b4e8d0e6a01357f7e9287bd9fe54280717c4f382107bbb2c5aedc4de4d223fd` | `08676bd331822f8d39f68a211b74e43f62d168b6e487403cfbc3077d004e5a7a` | 4480 |
| `internal/mpq/member_body.go` | `5008c1e5111ae431a5d1462ed696b47b362c5c89bd4ca20db5c99c5d1d60af65` | `edb04fc4247b72f9038a1a20182c1f2e5fbb094c62ee6fedb13d39a96bf8551a` | 1782 |
| `internal/mpq/memory_base.go` | `5525085102bd249b071d83035cbc0eac668619e463f2b0b14211ee37a56a73f1` | `cbe19bb97b02003cb23c3db8866c6f14a9139844f11097c8977a57a71a41d19f` | 13739 |
| `internal/mpq/named_members.go` | `f400212f71e9f5b7c2454ed50ac32c3c1845030a4b9fe8082ee2e99125aeb66b` | `f400212f71e9f5b7c2454ed50ac32c3c1845030a4b9fe8082ee2e99125aeb66b` | 2430 |
| `internal/mpq/save_checks.go` | `2ca19e41018bd3e7085841d121a03ba12ab3affd0e3b1dca7ff2c1d49b78dd74` | `ea608e800564fb083b472fc4a53e49dc74ea4a4999a5ace0326eb04962b05bea` | 9434 |
| `internal/mpq/save_hash.go` | `b558a0b686fb4921989ef07e4d9da70227a930a10bd70f9275271ed9c5f1e444` | `404840c29c455be282b47101ee860393eb5fd18ae6eba4bdcaf6d38ae37e06d9` | 1149 |
| `internal/mpq/save.go` | `6ebcea3a5087e9360ed1c939513f0337984f9052bb33494e864de8453633c2bc` | `6ebcea3a5087e9360ed1c939513f0337984f9052bb33494e864de8453633c2bc` | 9656 |
| `internal/stormlib/capacity.go` | `55aeae1dd5f5ad546278b1e2e262a8948837f035f7556069ce377136486859b9` | `55aeae1dd5f5ad546278b1e2e262a8948837f035f7556069ce377136486859b9` | 5241 |
| `internal/stormlib/directory.go` | `b52d6223de9b2152bfe6210fa1253f0dde991f8ac0d657e4e67d106296e740b9` | `b52d6223de9b2152bfe6210fa1253f0dde991f8ac0d657e4e67d106296e740b9` | 7699 |
| `internal/stormlib/named_members.go` | `bb2d7164bc493f2010fd1d91b5de151271ea67e91dee88ed0ad3a839c0d4b73a` | `bb2d7164bc493f2010fd1d91b5de151271ea67e91dee88ed0ad3a839c0d4b73a` | 5198 |
| `internal/stormlib/runtime_files.go` | `487ae4ed547ff6b37e3b55fc26b16e60dfa3daf7834b21b8b8a867dc206a40ae` | `c04b52d910f69f2062ae1eda359e52fd87b7e36ab92411b0f22201e81510f947` | 9435 |
| `internal/stormlib/save_safety.go` | `fb279e52c7bcc5b846368b043ba66b888f5de20a76253a1ed2d6d9c062a989e3` | `fb279e52c7bcc5b846368b043ba66b888f5de20a76253a1ed2d6d9c062a989e3` | 5445 |
| `internal/stormlib/stormlib.go` | `338332c71898d2a892dded78921f7f41fd1162beacb029bbe55ff9323a9b536e` | `338332c71898d2a892dded78921f7f41fd1162beacb029bbe55ff9323a9b536e` | 16241 |
| `internal/pathidentity/contains_other.go` | `1fd360c5d177f5b98f1b3b04eefed729ba0169b2fe2f0b14b4d2cc6ce4c7cd25` | `1fd360c5d177f5b98f1b3b04eefed729ba0169b2fe2f0b14b4d2cc6ce4c7cd25` | 263 |
| `internal/pathidentity/contains_windows.go` | `cb66317a2611ca9a4eb3038aa93ba7ac5b259d9afb3ed73ce050cc20f59e2356` | `cb66317a2611ca9a4eb3038aa93ba7ac5b259d9afb3ed73ce050cc20f59e2356` | 12007 |
| `internal/pathidentity/contains.go` | `f2965416a005cc894c5de9a344d5cacb1cfc223759ddaab2e11d4e75036d2f9b` | `f2965416a005cc894c5de9a344d5cacb1cfc223759ddaab2e11d4e75036d2f9b` | 517 |
| `internal/pathidentity/path_other.go` | `9f484acaa6ad80c021dd5f07f2f0d7d1c82b02920cb0d347f3d3bc3771c1eb50` | `9f484acaa6ad80c021dd5f07f2f0d7d1c82b02920cb0d347f3d3bc3771c1eb50` | 238 |
| `internal/pathidentity/path_windows.go` | `ed936b25d5955cb83af1db63bae0a8ad4f5e17b074d06ab322f13f861070df9a` | `ed936b25d5955cb83af1db63bae0a8ad4f5e17b074d06ab322f13f861070df9a` | 1452 |
| `internal/pathidentity/path.go` | `4d0c4d39ea2b831a75c430df3409c5fc36924cad55a1e24570f98bcd61bec576` | `4d0c4d39ea2b831a75c430df3409c5fc36924cad55a1e24570f98bcd61bec576` | 1782 |
| `internal/memberbody/body.go` | `3f50a5e781da31a6c97ff3cf7eaf84853a9290b17549624938ec02105c16abd5` | `3f50a5e781da31a6c97ff3cf7eaf84853a9290b17549624938ec02105c16abd5` | 2110 |
| `internal/jpegscan/jpeg.go` | `e65b84a2e2500e1178ec148cdc47ff0ff5588c64568247d5af0c3339202bdd61` | `e65b84a2e2500e1178ec148cdc47ff0ff5588c64568247d5af0c3339202bdd61` | 20407 |
| `internal/jpegscan/standard.go` | `6d649106c870c2cff38b8fd0d07d619058770e4fbcea365d780ad2d1fd24a501` | `6d649106c870c2cff38b8fd0d07d619058770e4fbcea365d780ad2d1fd24a501` | 3226 |
| `internal/gamedata/blight.go` | `98b9f481feb08f060beff37a89bc4829ccb3aa4d1d106e0d877554755ad4c34b` | `98b9f481feb08f060beff37a89bc4829ccb3aa4d1d106e0d877554755ad4c34b` | 732 |
| `internal/gamedata/cliffs.go` | `c48dc03171678ed44539b58f97b1cfbb8f61785a02b69054e9dd4eddc911eb78` | `c48dc03171678ed44539b58f97b1cfbb8f61785a02b69054e9dd4eddc911eb78` | 833 |
| `internal/gamedata/gamedata.go` | `29c7a75ff353196b41c7116f47645e4b2d329057a1efd2a248c05380d45c0ece` | `1827db6db1382c0bb0ab292f7f1cf061a9fbba287f79ee7fcfd4f042f4226abf` | 11889 |
| `internal/gamedata/weather.go` | `2b51798735bb7ee4a639911362cd41642c2382bd9a0dd3e0b649140be7264129` | `2b51798735bb7ee4a639911362cd41642c2382bd9a0dd3e0b649140be7264129` | 5137 |
| `internal/war3/w3e/palette.go` | `565b087b594e3a8f66f73ab60de1b7c98dc79a8b695747f29519c9819c0d5886` | `565b087b594e3a8f66f73ab60de1b7c98dc79a8b695747f29519c9819c0d5886` | 7450 |
| `internal/war3/w3e/w3e.go` | `692ea8fa1c6c7bc0bb0aaef86083aa619336489a4c31bf05a8396c7371d990e9` | `692ea8fa1c6c7bc0bb0aaef86083aa619336489a4c31bf05a8396c7371d990e9` | 11104 |
| `internal/war3/doo/build.go` | `a7177d0355d3012e171e23ef5c63cfcf7a18b09c2af1a02916169947c3712e4d` | `a7177d0355d3012e171e23ef5c63cfcf7a18b09c2af1a02916169947c3712e4d` | 3138 |
| `internal/war3/doo/doo.go` | `174f7867df8c4f4bcf3e6b1394db35ffdd0eeb6792327cac2158a98cb90020be` | `174f7867df8c4f4bcf3e6b1394db35ffdd0eeb6792327cac2158a98cb90020be` | 6073 |
| `internal/war3/doo/special.go` | `e8e05ffe7afc525ba4e544be53be97dd587c50b4b1910cbc3ab3311e6f10bfa1` | `e8e05ffe7afc525ba4e544be53be97dd587c50b4b1910cbc3ab3311e6f10bfa1` | 2382 |
| `internal/war3/mdx/alpha.go` | `1048ec644d18640585d7e346ff917918bee94591a9632c60f23112a1bd3955c8` | `1048ec644d18640585d7e346ff917918bee94591a9632c60f23112a1bd3955c8` | 643 |
| `internal/war3/mdx/animation_handle_retention.go` | `9f5f1c01edd81e188023eb15a7e6cada6bbfb4b1c473da11edb75d1959715e5c` | `9f5f1c01edd81e188023eb15a7e6cada6bbfb4b1c473da11edb75d1959715e5c` | 5160 |
| `internal/war3/mdx/animation.go` | `6f667836905e7481041a30b244c786c201bf8657f24e66256464c98f7a7a51cd` | `6f667836905e7481041a30b244c786c201bf8657f24e66256464c98f7a7a51cd` | 11520 |
| `internal/war3/mdx/camera_metadata.go` | `9dd2372ca4deba9219b02712d0dc67e29047216e9401b634d4dd5898c43e9ad8` | `9dd2372ca4deba9219b02712d0dc67e29047216e9401b634d4dd5898c43e9ad8` | 2611 |
| `internal/war3/mdx/classic_layer_uv.go` | `8df8be89c992f581be4812ff9a7939ee1096e66813e33684040bcd5bed24cf22` | `8df8be89c992f581be4812ff9a7939ee1096e66813e33684040bcd5bed24cf22` | 849 |
| `internal/war3/mdx/classic_texture_matrix_state.go` | `2ac5c55b0341d616a2d877956363980a1f2e4d6ea3dc9674b3d1bf5f7d62a689` | `2ac5c55b0341d616a2d877956363980a1f2e4d6ea3dc9674b3d1bf5f7d62a689` | 1191 |
| `internal/war3/mdx/event_nodes.go` | `b41d6ff0700912b0e8755204af28c16c6e85837ac8dfdfd321a84cc0dccad7e9` | `b41d6ff0700912b0e8755204af28c16c6e85837ac8dfdfd321a84cc0dccad7e9` | 1120 |
| `internal/war3/mdx/geoset_draws.go` | `82e35e627fbe434b81c6aac9068b920fdae50a587a4117d7fe2bb985378993f3` | `82e35e627fbe434b81c6aac9068b920fdae50a587a4117d7fe2bb985378993f3` | 1457 |
| `internal/war3/mdx/geoset_primitives.go` | `5d5ee93f1fe91656f74c9b8e485625c0bd8e0846c3e351434676acbfb4fb0efc` | `5d5ee93f1fe91656f74c9b8e485625c0bd8e0846c3e351434676acbfb4fb0efc` | 5052 |
| `internal/war3/mdx/legacy_effects.go` | `4b2df6c54843c35259056363c5c2d15a59dfc30398bcee760b7b8a8badea00f6` | `4b2df6c54843c35259056363c5c2d15a59dfc30398bcee760b7b8a8badea00f6` | 10039 |
| `internal/war3/mdx/light_color.go` | `4fb76f714460777f88ce08a24f26a2cfab95a02de92187ab6024de267e792ed1` | `4fb76f714460777f88ce08a24f26a2cfab95a02de92187ab6024de267e792ed1` | 3460 |
| `internal/war3/mdx/lighting.go` | `24d199c7e8f0b89b670cf695b13024fd5ec63af9cdbde898adbb7e03dbab1e78` | `24d199c7e8f0b89b670cf695b13024fd5ec63af9cdbde898adbb7e03dbab1e78` | 4793 |
| `internal/war3/mdx/mdl_effects.go` | `118a7ce1636adc364b4e22deb4aff7265b169e572d628ffe4f6b3dca6ec42a99` | `118a7ce1636adc364b4e22deb4aff7265b169e572d628ffe4f6b3dca6ec42a99` | 7752 |
| `internal/war3/mdx/mdl_encode.go` | `af629fd9043ce23ff8a05c8cb37c4f260ec77c62e9e0331de6af0942ed1192ed` | `af629fd9043ce23ff8a05c8cb37c4f260ec77c62e9e0331de6af0942ed1192ed` | 10169 |
| `internal/war3/mdx/mdl_environment.go` | `211f6f96ff0510e12b22c752c1739b1078b082cc2795500803ee9329c3fe2151` | `211f6f96ff0510e12b22c752c1739b1078b082cc2795500803ee9329c3fe2151` | 5367 |
| `internal/war3/mdx/mdl_geometry.go` | `cbab4227bfffc02cfa30bbe8a5f361eb9afa1033b677813f48146c3107ddf138` | `cbab4227bfffc02cfa30bbe8a5f361eb9afa1033b677813f48146c3107ddf138` | 7978 |
| `internal/war3/mdx/mdl_lexer.go` | `908ca45932865908be0a450db358930519256f74ab04a801bd2ad8a7f4e6f5d9` | `908ca45932865908be0a450db358930519256f74ab04a801bd2ad8a7f4e6f5d9` | 4511 |
| `internal/war3/mdx/mdl_nodes.go` | `f2f3086022523ffe2fa0ccf29462bde27add12a85da42a2eb43c7b31100b81a8` | `f2f3086022523ffe2fa0ccf29462bde27add12a85da42a2eb43c7b31100b81a8` | 6659 |
| `internal/war3/mdx/mdl_sections.go` | `157853fd5a87073fc8225d2e8295b8bd2704be590381ca225d8f44c5d3d76205` | `157853fd5a87073fc8225d2e8295b8bd2704be590381ca225d8f44c5d3d76205` | 9312 |
| `internal/war3/mdx/mdl_syntax.go` | `7ca117bcc4e4e254bad7791ff05fcb7a3f073a572eec1d9a263fd862ba759cb4` | `7ca117bcc4e4e254bad7791ff05fcb7a3f073a572eec1d9a263fd862ba759cb4` | 2920 |
| `internal/war3/mdx/mdl.go` | `49588513555049f0d5c0ca50cdb6cfe85a6d439b366ba85ea0c3691b40adfec0` | `49588513555049f0d5c0ca50cdb6cfe85a6d439b366ba85ea0c3691b40adfec0` | 8347 |
| `internal/war3/mdx/mdx.go` | `7a48a28a644bac283724d4e7eab381558df6270ff2c6246fc4b29babaea5bd65` | `7a48a28a644bac283724d4e7eab381558df6270ff2c6246fc4b29babaea5bd65` | 31346 |
| `internal/war3/mdx/native_node_transform.go` | `6946fa438fe2705640fbd8566be6728d801c6d43805cd9bce4f1893c88b2309c` | `6946fa438fe2705640fbd8566be6728d801c6d43805cd9bce4f1893c88b2309c` | 15171 |
| `internal/war3/mdx/native_track_sampling.go` | `a0dfd910f45772aa53eec3dae7db210bfd00074c974eaf69c770307fb6115b93` | `a0dfd910f45772aa53eec3dae7db210bfd00074c974eaf69c770307fb6115b93` | 4679 |
| `internal/war3/mdx/native_track_windows.go` | `2cb261e2bed171a000338383d8784918768bb33a024e1a44688932f591bcf84f` | `2cb261e2bed171a000338383d8784918768bb33a024e1a44688932f591bcf84f` | 1175 |
| `internal/war3/mdx/particles.go` | `158c808d4bbeae37c04efc0f7cb4c9b90a4951d79317b9a5fa238b5ae6657b93` | `158c808d4bbeae37c04efc0f7cb4c9b90a4951d79317b9a5fa238b5ae6657b93` | 9698 |
| `internal/war3/mdx/runtime.go` | `4e03953013af003af331a6fe0c29bba9147b936ff23f5ad4377e65e894c98778` | `4e03953013af003af331a6fe0c29bba9147b936ff23f5ad4377e65e894c98778` | 10328 |
| `internal/war3/mdx/scene_lights.go` | `c0a1bfea4e83861ade498415be49951cb0a9a1735dc5608c6a664bd90f880ce3` | `c0a1bfea4e83861ade498415be49951cb0a9a1735dc5608c6a664bd90f880ce3` | 1758 |
| `internal/war3/mdx/skeleton.go` | `7364f76d590f2e70c5ae97705bd162d43150b4232194dc89497168bba4cffba0` | `7364f76d590f2e70c5ae97705bd162d43150b4232194dc89497168bba4cffba0` | 13278 |
| `internal/war3/mdx/skin_palette.go` | `05a093d667082480f38f8f137522b8d86e1fb8bbc4da3b7e637da3bd1f12e5a1` | `05a093d667082480f38f8f137522b8d86e1fb8bbc4da3b7e637da3bd1f12e5a1` | 7606 |
| `internal/war3/mdx/skin_sampler.go` | `ee934eeeef40701f86275382ad68eaf568f265285f42591e51fe97f836b9a104` | `ee934eeeef40701f86275382ad68eaf568f265285f42591e51fe97f836b9a104` | 5995 |
| `internal/war3/mdx/skin_sampling_plan.go` | `973c900689f5efe1491d3cef9baf13d54c886a2d1fe5dd65c611f6b60dca3a8b` | `973c900689f5efe1491d3cef9baf13d54c886a2d1fe5dd65c611f6b60dca3a8b` | 1624 |
| `internal/war3/mdx/sound_nodes.go` | `1534fdee981e8e293949696dfcec496b572365eeaf3c718bd0a698e320c0386b` | `1534fdee981e8e293949696dfcec496b572365eeaf3c718bd0a698e320c0386b` | 2542 |
| `internal/war3/mdx/source_asset.go` | `c96598648f03af4ba6c4115cc487dbbf5a7bbc43465ab941ec2c0369a717604f` | `c96598648f03af4ba6c4115cc487dbbf5a7bbc43465ab941ec2c0369a717604f` | 6517 |
| `internal/war3/mdx/texture_animation.go` | `27ae4149817f828ce237f7117598f4cbcd794576037a946edf7b59be35cff4db` | `27ae4149817f828ce237f7117598f4cbcd794576037a946edf7b59be35cff4db` | 5980 |
| `internal/war3/mdx/track_runtime.go` | `19b5ffe928fd124cba0a295177203d026fadfa2ea321b01aa088b85d9e958079` | `19b5ffe928fd124cba0a295177203d026fadfa2ea321b01aa088b85d9e958079` | 1405 |
| `internal/war3/mdx/uv_sets.go` | `cc8db173be60f60b9b15936fedb3ce232df26cf490e5e7ed15e9200894e0451b` | `cc8db173be60f60b9b15936fedb3ce232df26cf490e5e7ed15e9200894e0451b` | 1110 |
| `internal/war3/mdx/visual_node_publication.go` | `124b7686511eed6f6818bc16506e2521e949f7eece18c913ddf995026b50e5e6` | `124b7686511eed6f6818bc16506e2521e949f7eece18c913ddf995026b50e5e6` | 2431 |
| `internal/war3/slk/slk.go` | `408aff46ba9eb9a5992eb57b70b3f49a0157abcd6f6fcacb337e1e29207dd2a0` | `408aff46ba9eb9a5992eb57b70b3f49a0157abcd6f6fcacb337e1e29207dd2a0` | 6029 |
| `internal/war3/blp/blp.go` | `6f868021e11cc21254fd04b82cf99cf4f96ad4239f4c619527b209bb0c432769` | `9e286e1272e629ee88934f00243878402c4b91dee377352495d7f353164bfdac` | 16858 |
| `internal/war3/blp/blp2.go` | `f570f7a7051b3ad2f8e283c28c4267b50d8287f13937c63ba6d93aab835e6e12` | `c9b30a675a32e95090d36ed7b081a07b1315d5c1fbff3f231d7a04973d897c69` | 3787 |
| `internal/war3/blp/mip.go` | `7b8d672ab440be21bc912ea01e4c42cdff32fb71d55e73ad0bdc7f3b5cf12a64` | `206fd675799642c2734b779fcbdbcb945d9a2544608543e3bda918f73d6153a8` | 4197 |
| `internal/war3/dds/blocks.go` | `a9a4c8b033e1ffedc4cb19becdc10f2baaaba2e516ce83a6cc7f79890a0c3ab8` | `a9a4c8b033e1ffedc4cb19becdc10f2baaaba2e516ce83a6cc7f79890a0c3ab8` | 3457 |
| `internal/war3/dds/dds.go` | `6d2d7a1fdd9ef542c5b7d0ff016f454f259f11d1810312f04f62f1200f2f6545` | `6d2d7a1fdd9ef542c5b7d0ff016f454f259f11d1810312f04f62f1200f2f6545` | 5320 |
| `internal/war3/tga/tga.go` | `5fcf6f5e6b23d1646deecdef3daa0699a6ea65d18572efef92727f9224946caf` | `5fcf6f5e6b23d1646deecdef3daa0699a6ea65d18572efef92727f9224946caf` | 6636 |
| `internal/war3/obj/build.go` | `ba7364af4ff8ec52812da4efb7c1d3f6a8fd8015da33e7d93f616762872a6490` | `ba7364af4ff8ec52812da4efb7c1d3f6a8fd8015da33e7d93f616762872a6490` | 5180 |
| `internal/war3/obj/obj.go` | `b965bab70a74525fc3f4b4de82d716c71bb48e428cbca7557ac59606afb198d2` | `b965bab70a74525fc3f4b4de82d716c71bb48e428cbca7557ac59606afb198d2` | 8837 |
| `internal/war3/texture/texture.go` | `e9b5a5a1d95f0ea59d9c2048d5736392dd34f1fa5f19edfcaa0c2dca55c56c78` | `bccd43b5bebf1affca5f946426db1b73bc3fffb12cc5bf5897141225f3b16f30` | 1008 |
| `thirdparty/embed.go` | `3c7ce166da7e5bc259b19c52686a0347c988b5cb541b5845fca79fbd3239f634` | `3c7ce166da7e5bc259b19c52686a0347c988b5cb541b5845fca79fbd3239f634` | 278 |
| `thirdparty/StormLib_x64.dll` | `ef65d7643a50f57afb8ae28691e71931d4962c16792b62c8a398dbec72fcfab2` | `ef65d7643a50f57afb8ae28691e71931d4962c16792b62c8a398dbec72fcfab2` | 387584 |
| `thirdparty/vcruntime140_1.dll` | `a7146c08f89fe5b04541ab507cdb59ff7b44534d4ba3c668a426c6450a03434e` | `a7146c08f89fe5b04541ab507cdb59ff7b44534d4ba3c668a426c6450a03434e` | 50112 |
| `thirdparty/vcruntime140.dll` | `d1f4225df2cd877dbf130d5668a021dce3f94118455ff5ec952061c30afc9ce7` | `d1f4225df2cd877dbf130d5668a021dce3f94118455ff5ec952061c30afc9ce7` | 178616 |
| `thirdparty/vulkan_loader.go` | `ab4a6b2603141e20db0e4936a88de7748f91d2d31779e5581ddc6c74e507c91c` | `ab4a6b2603141e20db0e4936a88de7748f91d2d31779e5581ddc6c74e507c91c` | 524 |
| `thirdparty/vulkan-1.dll` | `1c054539d266d8257105addd5a7cb44dab9d992c9ed1fbdfed5332699af72eb6` | `1c054539d266d8257105addd5a7cb44dab9d992c9ed1fbdfed5332699af72eb6` | 999064 |
| `thirdparty/VULKAN-LOADER.md` | `044515b9a3d170a754b8f90e9f752479c53bfe088d23c52a05b625df58fcbfa7` | `044515b9a3d170a754b8f90e9f752479c53bfe088d23c52a05b625df58fcbfa7` | 5242 |
| `thirdparty/licenses/Go-LICENSE.txt` | `cfafa52502a751f278b6da9566fa8ec1f1dfaea516283ab56acbb7838f87384a` | `cfafa52502a751f278b6da9566fa8ec1f1dfaea516283ab56acbb7838f87384a` | 1480 |
| `thirdparty/licenses/Microsoft-Visual-Cpp-Runtime-LICENSE.txt` | `fcd3649a1ea1ed04d849521aca4950ca3db98b3a69f542b51d94cf71f4f17b64` | `fcd3649a1ea1ed04d849521aca4950ca3db98b3a69f542b51d94cf71f4f17b64` | 11943 |
| `thirdparty/licenses/StormLib-LICENSE.txt` | `50b128e6750ed9d887e7a5748a6021238bb2f3bf34a5dd2768c410d932069e35` | `50b128e6750ed9d887e7a5748a6021238bb2f3bf34a5dd2768c410d932069e35` | 1108 |
| `thirdparty/licenses/Vulkan-Loader-LICENSE.txt` | `43c0a37e6a0fa7ff3c843b3ec5a4fac84b712558ddac103fbd4c1649662a9ece` | `43c0a37e6a0fa7ff3c843b3ec5a4fac84b712558ddac103fbd4c1649662a9ece` | 11661 |
| `thirdparty/licenses/Vulkan-Loader-THIRD-PARTY-NOTICES.txt` | `efce9fac020f7e7e0f38f6684200de23145af14729d04507829d62871d385a81` | `efce9fac020f7e7e0f38f6684200de23145af14729d04507829d62871d385a81` | 2261 |

上述固定runtime包含StormLib、Microsoft Visual C++ runtime、Vulkan Loader及各自原文许可，Go许可一并打包；Kaiju许可随固定依赖保留。VULKAN-LOADER.md为原来源说明的字节复制，旧项目路径仅指来源，不是V3运行时依赖。后续本项目功能改动另列开发检查点，不把当前导入SHA冒成未来始终未改。
