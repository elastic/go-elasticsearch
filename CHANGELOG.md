# Changelog

## [9.6.0](https://github.com/elastic/go-elasticsearch/compare/v9.5.3...v9.6.0) (2026-12-07)


### ⚠ BREAKING CHANGES

* **Typed API:** RouteSlice is removed from bulk, count, delete, delete_by_query, explain, get, index, mget, mtermvectors, search, termvectors, update and update_by_query, and takes a list of values in msearch, search_shards and validate_query.
* **Typed API:** Failures in reindex, update_by_query and delete_by_query responses is now a list of BulkByPaginatedSearchFailure, a union of *BulkIndexByScrollFailure and ShardFailure.
* **Typed API:** TopMetricsAggregation no longer has Field, Missing and Script; FieldCollapse.Collapse and DatasetFieldMapping.Path are removed.
* **Typed API:** security: the CreateApiKey name is now required, GetServiceAccounts returns ServiceAccountInfo values (RoleDescriptorWrapper is removed), Role.Global is now a GlobalPrivilege, and ApplicationGlobalUserPrivileges.Manage is now a pointer.
* **Typed API:** HotThreads Sort now takes a ThreadSortOrder; Segment.Compound and Segment.Version are now pointers; DenseVectorOffHeapStats.Fielddata now maps to DenseVectorFieldOffHeapStats.
* **Typed API:** QueryVector in kNN queries, searches and retrievers is now a union of a float array and a base64 string; in the DSL, use esdsl.NewQueryVector().Floats(...).
* **esapi:** the Search slice parameter (SearchRequest.Slice and Search.WithSlice) now takes a list of values.

### Features

* **esapi:** Update 9.6 client from spec b17a03b ([ca69953](https://github.com/elastic/go-elasticsearch/commit/ca69953f836d5a3f77fb9b07a115b4b85db407cf))
* **Typed API:** Update 9.6 client from spec 58201ec7f ([3baf56e](https://github.com/elastic/go-elasticsearch/commit/3baf56ef7868e443c3950c31f81531ba1f8d5e4e))


### Bug Fixes

* **build:** Normalize legacy manifest timestamps to UTC ([#1588](https://github.com/elastic/go-elasticsearch/issues/1588)) ([f13cda0](https://github.com/elastic/go-elasticsearch/commit/f13cda04963bfeb467279a4f1151dbe71d76a90d))
* **build:** Retain snapshot fallback when the release index fails ([#1589](https://github.com/elastic/go-elasticsearch/issues/1589)) ([17ebbb5](https://github.com/elastic/go-elasticsearch/commit/17ebbb57fd68b95966a6d1004e35e9237c7d1b07))
* **ci:** Pin ESAPI generator tooling ([#1548](https://github.com/elastic/go-elasticsearch/issues/1548)) ([f140830](https://github.com/elastic/go-elasticsearch/commit/f14083019312de66451826224234628c65658b1a))
* **ci:** Remove unnecessary goimports installation ([#1550](https://github.com/elastic/go-elasticsearch/issues/1550)) ([e06041b](https://github.com/elastic/go-elasticsearch/commit/e06041b9da5ebe337d332ed5241e3dbfbe1b6701))
* **esutil:** Reject expired contexts in BulkIndexer.Add ([#1586](https://github.com/elastic/go-elasticsearch/issues/1586)) ([ecf1c4c](https://github.com/elastic/go-elasticsearch/commit/ecf1c4cca65465825b70eab6478e36cd31183d79))


### Miscellaneous Chores

* **Typed API:** Failures in reindex, update_by_query and delete_by_query responses is now a list of BulkByPaginatedSearchFailure, a union of *BulkIndexByScrollFailure and ShardFailure. ([3baf56e](https://github.com/elastic/go-elasticsearch/commit/3baf56ef7868e443c3950c31f81531ba1f8d5e4e))
* **Typed API:** HotThreads Sort now takes a ThreadSortOrder; Segment.Compound and Segment.Version are now pointers; DenseVectorOffHeapStats.Fielddata now maps to DenseVectorFieldOffHeapStats. ([3baf56e](https://github.com/elastic/go-elasticsearch/commit/3baf56ef7868e443c3950c31f81531ba1f8d5e4e))
* **Typed API:** RouteSlice is removed from bulk, count, delete, delete_by_query, explain, get, index, mget, mtermvectors, search, termvectors, update and update_by_query, and takes a list of values in msearch, search_shards and validate_query. ([3baf56e](https://github.com/elastic/go-elasticsearch/commit/3baf56ef7868e443c3950c31f81531ba1f8d5e4e))
* **Typed API:** Security: the CreateApiKey name is now required, GetServiceAccounts returns ServiceAccountInfo values (RoleDescriptorWrapper is removed), Role.Global is now a GlobalPrivilege, and ApplicationGlobalUserPrivileges.Manage is now a pointer. ([3baf56e](https://github.com/elastic/go-elasticsearch/commit/3baf56ef7868e443c3950c31f81531ba1f8d5e4e))
* **Typed API:** TopMetricsAggregation no longer has Field, Missing and Script; FieldCollapse.Collapse and DatasetFieldMapping.Path are removed. ([3baf56e](https://github.com/elastic/go-elasticsearch/commit/3baf56ef7868e443c3950c31f81531ba1f8d5e4e))

## [9.5.0](https://github.com/elastic/go-elasticsearch/compare/v9.4.2...v9.5.0) (2026-08-04)


### Features

* Add RouteSlice capabilities ([5b7dd8a](https://github.com/elastic/go-elasticsearch/commit/5b7dd8a71a8bcf62566982709e39d46b0e27be44))
* **esapi:** Update 9.5 client from spec 4a53326 ([#1541](https://github.com/elastic/go-elasticsearch/issues/1541)) ([bcdfdb7](https://github.com/elastic/go-elasticsearch/commit/bcdfdb7049d1197a15347114dde92e7d9a5827ef))
* **Typed API:** Update 9.5 client to spec 37285cb ([#1532](https://github.com/elastic/go-elasticsearch/issues/1532)) ([1266ad2](https://github.com/elastic/go-elasticsearch/commit/1266ad245ebc1f0a00dbb248806f64b8ceb0bb3b))

## [9.4.3](https://github.com/elastic/go-elasticsearch/compare/v9.4.2...v9.4.3) (2026-08-04)


### Features

* **Typed API:** Update 9.4 client to spec aad9207 [#1533](https://github.com/elastic/go-elasticsearch/issues/1533) ([7732b79](https://github.com/elastic/go-elasticsearch/commit/7732b7986b1a20e70cbda1867b8afc14feadcdae))

## [9.3.6](https://github.com/elastic/go-elasticsearch/compare/v9.3.5...v9.3.6) (2026-08-04)


### Features

* **esapi:** Update 9.3 client from spec 17b451d ([#1553](https://github.com/elastic/go-elasticsearch/issues/1553)) ([9b25ff4](https://github.com/elastic/go-elasticsearch/commit/9b25ff4d0dcd505f2ba334d1fa0b12ddc023c067))
* **Typed API:** Update 9.3 client to spec 17fab0b ([#1531](https://github.com/elastic/go-elasticsearch/issues/1531)) ([02eb5fd](https://github.com/elastic/go-elasticsearch/commit/02eb5fd2c6375c60610ba06850a35fbed04bd625))

## [8.19.7](https://github.com/elastic/go-elasticsearch/compare/v8.19.6...v8.19.7) (2026-07-20)


### Features

* **Typed API:** Update 8.19 client to spec c799312 ([#1530](https://github.com/elastic/go-elasticsearch/issues/1530)) ([8f2cb5e](https://github.com/elastic/go-elasticsearch/commit/8f2cb5eb3fcaee71d237872c5dbd1859e61c7e3a))

## [9.4.2](https://github.com/elastic/go-elasticsearch/compare/v9.4.1...v9.4.2) (2026-06-22)


### Bug Fixes

* **esutil:** Omit empty routing query param in BulkIndexer ([#1515](https://github.com/elastic/go-elasticsearch/issues/1515)) ([3845bb1](https://github.com/elastic/go-elasticsearch/commit/3845bb1fe082d2276c8de94e911569b4bec1576f))

## [9.3.5](https://github.com/elastic/go-elasticsearch/compare/v9.3.4...v9.3.5) (2026-06-22)


### Bug Fixes

* **esutil:** Omit empty routing query param in BulkIndexer ([#1514](https://github.com/elastic/go-elasticsearch/issues/1514)) ([f9640f0](https://github.com/elastic/go-elasticsearch/commit/f9640f0ea7e5f7a48dffd9df737c30de0941b2c9))

## [9.4.1](https://github.com/elastic/go-elasticsearch/compare/v9.4.0...v9.4.1) (2026-05-11)


### ⚠ BREAKING CHANGES

* **client:** (*elasticsearch.Client).ToTyped() is removed. Use elasticsearch.NewTypedFrom(c) instead.

### Bug Fixes

* **client:** Remove (*Client).ToTyped() to fix binary-size regression ([#1480](https://github.com/elastic/go-elasticsearch/issues/1480)) ([86e8f65](https://github.com/elastic/go-elasticsearch/commit/86e8f65c4394177be1e2db2096be625c152d4faa))

## [9.3.4](https://github.com/elastic/go-elasticsearch/compare/v9.3.3...v9.3.4) (2026-05-11)


### ⚠ BREAKING CHANGES

* **client:** (*elasticsearch.Client).ToTyped() is removed. Use elasticsearch.NewTypedFrom(c) instead.

### Bug Fixes

* **client:** Remove (*Client).ToTyped() to fix binary-size regression ([#1479](https://github.com/elastic/go-elasticsearch/issues/1479)) ([7d5b37e](https://github.com/elastic/go-elasticsearch/commit/7d5b37ea792bf1f31b50f8e54623933f2117221a))

## [9.2.6](https://github.com/elastic/go-elasticsearch/compare/v9.2.5...v9.2.6) (2026-05-11)


### ⚠ BREAKING CHANGES

* **client:** (*elasticsearch.Client).ToTyped() is removed. Use elasticsearch.NewTypedFrom(c) instead.

### Bug Fixes

* **client:** Remove (*Client).ToTyped() to fix binary-size regression ([#1478](https://github.com/elastic/go-elasticsearch/issues/1478)) ([e328483](https://github.com/elastic/go-elasticsearch/commit/e328483f0a8b3c297cde86b1069dabadedf38266))

## [8.19.6](https://github.com/elastic/go-elasticsearch/compare/v8.19.5...v8.19.6) (2026-05-11)


### ⚠ BREAKING CHANGES

* **client:** (*elasticsearch.Client).ToTyped() is removed. Use elasticsearch.NewTypedFrom(c) instead.

### Bug Fixes

* **client:** Remove (*Client).ToTyped() to fix binary-size regression ([#1477](https://github.com/elastic/go-elasticsearch/issues/1477)) ([078f8ec](https://github.com/elastic/go-elasticsearch/commit/078f8ec58ee588a6b059d0fb9cffe05e6cf26433))

## [9.4.0](https://github.com/elastic/go-elasticsearch/compare/v9.3.3...v9.4.0) (2026-05-05)


### ⚠ BREAKING CHANGES

* **esutil:** default Client to elasticsearch.NewBase in NewBulkIndexer
* **esapi:** params previously typed *int on ~25 esapi endpoints are now *int64 to match the spec long type. Call sites passing untyped integer literals keep compiling; call sites passing a typed int variable need an int64(...) cast.

### Features

* Add AutoDrainBody option for automatic response body draining ([#1373](https://github.com/elastic/go-elasticsearch/issues/1373)) ([4a7dfdf](https://github.com/elastic/go-elasticsearch/commit/4a7dfdff074984dc8ee64e9b01c808ff60b5bc88))
* **client:** Add (*Client).ToTyped() conversion method ([#1449](https://github.com/elastic/go-elasticsearch/issues/1449)) ([6d5f630](https://github.com/elastic/go-elasticsearch/commit/6d5f630c037a1cc48a0206737472146cc940576a))
* Deprecate legacy Config-based constructors ([#1378](https://github.com/elastic/go-elasticsearch/issues/1378)) ([30dad2d](https://github.com/elastic/go-elasticsearch/commit/30dad2d4469c9b6eeee9789941046f9466f723d9))
* **esutil:** Add Flush method to BulkIndexer for explicit flush-and-wait ([#1360](https://github.com/elastic/go-elasticsearch/issues/1360)) ([e61767b](https://github.com/elastic/go-elasticsearch/commit/e61767b69dbdfc4a340928c31a8cf96a8afd29c7))
* **esutil:** Add FlushJitter option to BulkIndexer ([#1442](https://github.com/elastic/go-elasticsearch/issues/1442)) ([5e9828b](https://github.com/elastic/go-elasticsearch/commit/5e9828beb0c49294a46ff6a8dc35480656c5c901))
* **esutil:** Default Client to elasticsearch.NewBase in NewBulkIndexer ([60905b7](https://github.com/elastic/go-elasticsearch/commit/60905b7c1d6349719cf44d489561b62342b5e134))
* **Typed API:** Update 9.4 client to spec fcf537e ([#1455](https://github.com/elastic/go-elasticsearch/issues/1455)) ([4aa8c6e](https://github.com/elastic/go-elasticsearch/commit/4aa8c6edff8a4cd2edce4e8a9455dc91101e6938))
* **Typed API:** Update client from spec 836fca8 ([27b32e4](https://github.com/elastic/go-elasticsearch/commit/27b32e40d9b1c3be12665db5d6431a62c58f80aa))


### Bug Fixes

* **esapi:** Regenerate esapi with *int64 for long-typed params ([#1402](https://github.com/elastic/go-elasticsearch/issues/1402)) ([84b4bf8](https://github.com/elastic/go-elasticsearch/commit/84b4bf81833352428f159fb899204784ee0e28ec))
* **gen:** Map spec long to *int64 for esapi params ([#1394](https://github.com/elastic/go-elasticsearch/issues/1394)) ([34db2b1](https://github.com/elastic/go-elasticsearch/commit/34db2b1fe70b409a7419e29f50c35a1966528c0c))
* **gen:** Support *int64 fields in gen-tests output ([#1420](https://github.com/elastic/go-elasticsearch/issues/1420)) ([b8e1973](https://github.com/elastic/go-elasticsearch/commit/b8e19736e529235c2a33cc97b97c791c5abb8304))

## [9.3.3](https://github.com/elastic/go-elasticsearch/compare/v9.3.2...v9.3.3) (2026-04-27)


### ⚠ BREAKING CHANGES

* **esapi:** params previously typed *int on ~20 esapi endpoints are now *int64 to match the spec long type. Call sites passing untyped integer literals keep compiling; call sites passing a typed int variable need an int64(...) cast.

### Features

* **client:** Add (*Client).ToTyped() conversion method ([#1448](https://github.com/elastic/go-elasticsearch/issues/1448)) ([4d9a8c5](https://github.com/elastic/go-elasticsearch/commit/4d9a8c54168be58abb136557e0b705cec4aee198))
* **esutil:** Add FlushJitter option to BulkIndexer ([#1441](https://github.com/elastic/go-elasticsearch/issues/1441)) ([2b601d1](https://github.com/elastic/go-elasticsearch/commit/2b601d1d8ca404022d340dd9f9063163783125c8))


### Bug Fixes

* **esapi:** Regenerate esapi with *int64 for long-typed params ([#1403](https://github.com/elastic/go-elasticsearch/issues/1403)) ([6a630a2](https://github.com/elastic/go-elasticsearch/commit/6a630a2d4e6161228f19cccc6f801fa5634596d7))
* **gen:** Map spec long to *int64 for esapi params ([#1393](https://github.com/elastic/go-elasticsearch/issues/1393)) ([911ff9a](https://github.com/elastic/go-elasticsearch/commit/911ff9a42323484e8f54ecec2aa1d524af444d27))
* **gen:** Support *int64 fields in gen-tests output ([#1419](https://github.com/elastic/go-elasticsearch/issues/1419)) ([2da1373](https://github.com/elastic/go-elasticsearch/commit/2da1373f1f1181526716850eed8438c0c45cc4e7))

## [9.2.5](https://github.com/elastic/go-elasticsearch/compare/v9.2.4...v9.2.5) (2026-04-27)


### ⚠ BREAKING CHANGES

* **esapi:** params previously typed *int on ~20 esapi endpoints are now *int64 to match the spec long type. Call sites passing untyped integer literals keep compiling; call sites passing a typed int variable need an int64(...) cast.

### Features

* **client:** Add (*Client).ToTyped() conversion method ([#1447](https://github.com/elastic/go-elasticsearch/issues/1447)) ([78ce95c](https://github.com/elastic/go-elasticsearch/commit/78ce95cfe80611b3359131eabc2094fb54577ec3))
* **esutil:** Add FlushJitter option to BulkIndexer ([#1440](https://github.com/elastic/go-elasticsearch/issues/1440)) ([9f768d2](https://github.com/elastic/go-elasticsearch/commit/9f768d2a89735b0577f7abe421f5c7de6885dfa9))


### Bug Fixes

* **esapi:** Regenerate esapi with *int64 for long-typed params ([#1421](https://github.com/elastic/go-elasticsearch/issues/1421)) ([e30cdb6](https://github.com/elastic/go-elasticsearch/commit/e30cdb6f2a67ee202eb323d96f12c8d6ce6fc23c))
* **gen:** Map spec long to *int64 for esapi params ([#1392](https://github.com/elastic/go-elasticsearch/issues/1392)) ([ef6e458](https://github.com/elastic/go-elasticsearch/commit/ef6e458627eaa2347cec196d85f5c7f5020992c2))
* **gen:** Normalize date URL part and param types to string ([#1415](https://github.com/elastic/go-elasticsearch/issues/1415)) ([a029ed0](https://github.com/elastic/go-elasticsearch/commit/a029ed077f658502f87b06aa0cd42a653b7ad5fb))
* **gen:** Pass []string to DeleteIndexTemplate in test boilerplate ([#1423](https://github.com/elastic/go-elasticsearch/issues/1423)) ([af25eed](https://github.com/elastic/go-elasticsearch/commit/af25eeddc9bf7ac4a73d5ddd0a282e1e48e46573))
* **gen:** Pass []string to DeletePrivileges in xpack test boilerplate ([#1424](https://github.com/elastic/go-elasticsearch/issues/1424)) ([d603097](https://github.com/elastic/go-elasticsearch/commit/d603097baed037dc16b828e82ac786cfb30e5c0b))
* **gen:** Support *int64 fields in gen-tests output ([#1418](https://github.com/elastic/go-elasticsearch/issues/1418)) ([3a61210](https://github.com/elastic/go-elasticsearch/commit/3a612105122ffd79ad6a7e20801ea4b5935f984e))

## [8.19.5](https://github.com/elastic/go-elasticsearch/compare/v8.19.4...v8.19.5) (2026-04-21)


### ⚠ BREAKING CHANGES

* **esapi:** params previously typed *int on ~20 esapi endpoints are now *int64 to match the spec long type. Call sites passing untyped integer literals keep compiling; call sites passing a typed int variable need an int64(...) cast.

### Features

* **client:** Add (*Client).ToTyped() conversion method ([#1450](https://github.com/elastic/go-elasticsearch/issues/1450)) ([5615aed](https://github.com/elastic/go-elasticsearch/commit/5615aed0f4d300552262af28932ba8c067b032e7))
* **esutil:** Add FlushJitter option to BulkIndexer ([#1439](https://github.com/elastic/go-elasticsearch/issues/1439)) ([f0ad701](https://github.com/elastic/go-elasticsearch/commit/f0ad701d50fcc751d93283e5e8e9a6fb4826500c))


### Bug Fixes

* **esapi:** Regenerate esapi with *int64 for long-typed params ([#1414](https://github.com/elastic/go-elasticsearch/issues/1414)) ([13e5d5e](https://github.com/elastic/go-elasticsearch/commit/13e5d5e2688f61c21cfaf663c165f4f9d8301d50))
* **gen:** Accept bool form for deprecated in URL parts and paths ([#1413](https://github.com/elastic/go-elasticsearch/issues/1413)) ([9874577](https://github.com/elastic/go-elasticsearch/commit/98745779b3636d84944d26ead07d7f81356d1961))
* **gen:** Map spec long to *int64 for esapi params ([#1391](https://github.com/elastic/go-elasticsearch/issues/1391)) ([9a2424c](https://github.com/elastic/go-elasticsearch/commit/9a2424c77d0125cc4a915eacd5b6c293fcbe280c))
* **gen:** Support *int64 fields in gen-tests output ([#1417](https://github.com/elastic/go-elasticsearch/issues/1417)) ([fa81ccf](https://github.com/elastic/go-elasticsearch/commit/fa81ccfdd75b0471dc2a4ac2e801d93203421f99))

## [9.3.2](https://github.com/elastic/go-elasticsearch/compare/v9.3.1...v9.3.2) (2026-04-16)


### ⚠ BREAKING CHANGES

* **Typed API:** update client from spec df81426

### Features

* Add AutoDrainBody option for automatic response body draining ([#1372](https://github.com/elastic/go-elasticsearch/issues/1372)) ([783c1ac](https://github.com/elastic/go-elasticsearch/commit/783c1acba726019d60579b985798f89ff2790ac5))
* Add functional options pattern for client instantiation ([#1295](https://github.com/elastic/go-elasticsearch/issues/1295)) ([#1323](https://github.com/elastic/go-elasticsearch/issues/1323)) ([c0a69b1](https://github.com/elastic/go-elasticsearch/commit/c0a69b19d4e5e2eb2a9dc51c7df8d60356594939))
* **esutil:** Add Flush method to BulkIndexer for explicit flush-and-wait ([#1363](https://github.com/elastic/go-elasticsearch/issues/1363)) ([892f0d6](https://github.com/elastic/go-elasticsearch/commit/892f0d652a25465a1ebf9f14683e51f48df0be15))
* **Typed API:** Improved generated code comments ([f37f7d1](https://github.com/elastic/go-elasticsearch/commit/f37f7d17abbcce255e1124f3d3f82e885566c0b3))
* **Typed API:** Update client from spec df81426 ([32ea244](https://github.com/elastic/go-elasticsearch/commit/32ea2446ee295a7f54137e82ff642db63637b20c))


### Bug Fixes

* **esapi:** Document Response.Body must be closed; fix leaks in examples ([#1313](https://github.com/elastic/go-elasticsearch/issues/1313)) ([3b3dd1e](https://github.com/elastic/go-elasticsearch/commit/3b3dd1e33bc8b91a0127c3b3abe986c6fcafb1f4))
* **esutil:** Deterministic context check in BulkIndexer.Close ([#1340](https://github.com/elastic/go-elasticsearch/issues/1340)) ([a02272b](https://github.com/elastic/go-elasticsearch/commit/a02272b6210e326981df3bacb8327d8133582f1c))
* **esutil:** Propagate caller context through BulkIndexer item callbacks ([#1316](https://github.com/elastic/go-elasticsearch/issues/1316)) ([d28cd9d](https://github.com/elastic/go-elasticsearch/commit/d28cd9dc91703ac40818216897e734ad9ff83ba9))
* **Typed API:** Context variable shadowing in TypedAPI Perform causing otel attributes to leak to parent span ([#1331](https://github.com/elastic/go-elasticsearch/issues/1331)) ([f37f7d1](https://github.com/elastic/go-elasticsearch/commit/f37f7d17abbcce255e1124f3d3f82e885566c0b3))

## [9.2.4](https://github.com/elastic/go-elasticsearch/compare/v9.2.3...v9.2.4) (2026-04-16)


### ⚠ BREAKING CHANGES

* **Typed API:** update client from spec 49022a2

### Features

* Add AutoDrainBody option for automatic response body draining ([#1371](https://github.com/elastic/go-elasticsearch/issues/1371)) ([3ece805](https://github.com/elastic/go-elasticsearch/commit/3ece8054d6363cf553edac29e3ef25cb5befd338))
* Add functional options pattern for client instantiation ([#1295](https://github.com/elastic/go-elasticsearch/issues/1295)) ([#1322](https://github.com/elastic/go-elasticsearch/issues/1322)) ([bf3b10b](https://github.com/elastic/go-elasticsearch/commit/bf3b10b1196774a09635a9d8e80e450e0195eeaa))
* **esutil:** Add Flush method to BulkIndexer for explicit flush-and-wait ([#1362](https://github.com/elastic/go-elasticsearch/issues/1362)) ([b4d2d73](https://github.com/elastic/go-elasticsearch/commit/b4d2d73ac413bf6e720316ba18db62c3892f575c))
* **Typed API:** Improved generated code comments ([f52219c](https://github.com/elastic/go-elasticsearch/commit/f52219ce281fa53d446375eaccf8b0259dd24000))
* **Typed API:** Update client from spec 49022a2 ([f32334d](https://github.com/elastic/go-elasticsearch/commit/f32334d71b19e4210fd44a00acc08ec112f1e808))


### Bug Fixes

* **esapi:** Document Response.Body must be closed; fix leaks in examples ([#1312](https://github.com/elastic/go-elasticsearch/issues/1312)) ([c680847](https://github.com/elastic/go-elasticsearch/commit/c68084784dc524b58e1846fd74864060646ab20a))
* **esutil:** Deterministic context check in BulkIndexer.Close ([#1339](https://github.com/elastic/go-elasticsearch/issues/1339)) ([0b34e21](https://github.com/elastic/go-elasticsearch/commit/0b34e213a1dc64d64a44b0d193e0617b59c24693))
* **esutil:** Propagate caller context through BulkIndexer item callbacks ([#1315](https://github.com/elastic/go-elasticsearch/issues/1315)) ([cf70e22](https://github.com/elastic/go-elasticsearch/commit/cf70e22390783d646287498a1d8a7222180275b0))
* **Typed API:** Context variable shadowing in TypedAPI Perform causing otel attributes to leak to parent span ([#1330](https://github.com/elastic/go-elasticsearch/issues/1330)) ([f52219c](https://github.com/elastic/go-elasticsearch/commit/f52219ce281fa53d446375eaccf8b0259dd24000))

## [8.19.4](https://github.com/elastic/go-elasticsearch/compare/v8.19.3...v8.19.4) (2026-04-16)


### ⚠ BREAKING CHANGES

* **Typed API:** update client from spec 6ee016a

### Features

* Add AutoDrainBody option for automatic response body draining ([#1370](https://github.com/elastic/go-elasticsearch/issues/1370)) ([c9a2b0b](https://github.com/elastic/go-elasticsearch/commit/c9a2b0b0e7ed10f44e0b2cf8374d7eea09851da3))
* Add functional options pattern for client instantiation  ([#1321](https://github.com/elastic/go-elasticsearch/issues/1321)) ([7561adf](https://github.com/elastic/go-elasticsearch/commit/7561adf790844fcd452b0c8e59e71d411d6cd8c3))
* **esutil:** Add Flush method to BulkIndexer for explicit flush-and-wait ([#1361](https://github.com/elastic/go-elasticsearch/issues/1361)) ([be8564d](https://github.com/elastic/go-elasticsearch/commit/be8564d3c7ada9b716eef73da43efb7659166a9e))
* **Typed API:** Improved generated code comments ([fe06c54](https://github.com/elastic/go-elasticsearch/commit/fe06c5464042d04515370275894e3e8a1c99851b))
* **Typed API:** Update client from spec 6ee016a ([74ed65d](https://github.com/elastic/go-elasticsearch/commit/74ed65da267c0efc909172df233edc88c853f089))


### Bug Fixes

* **esutil:** Deterministic context check in BulkIndexer.Close ([#1338](https://github.com/elastic/go-elasticsearch/issues/1338)) ([a00439e](https://github.com/elastic/go-elasticsearch/commit/a00439efa2561f1da7c431f170bcac400eda6bf9))
* **esutil:** Propagate caller context through BulkIndexer item callbacks ([#1314](https://github.com/elastic/go-elasticsearch/issues/1314)) ([ca77d44](https://github.com/elastic/go-elasticsearch/commit/ca77d4484355780c7e65ee4aac3c7a86f20943b2))
* **Typed API:** Context variable shadowing in TypedAPI Perform causing otel attributes to leak to parent span ([#1329](https://github.com/elastic/go-elasticsearch/issues/1329)) ([fe06c54](https://github.com/elastic/go-elasticsearch/commit/fe06c5464042d04515370275894e3e8a1c99851b))

## [9.3.1](https://github.com/elastic/go-elasticsearch/compare/v9.3.0...v9.3.1) (2026-02-11)


### Bug Fixes

* **bulk_indexer:** Enable instrumentation support in bulk index requests ([#1243](https://github.com/elastic/go-elasticsearch/issues/1243)) ([3300e5d](https://github.com/elastic/go-elasticsearch/commit/3300e5dc4c30160090064b197d3f952e5e0569b6))
* **esutil:** Avoid duplicate bulk indexer OnError callbacks ([#1251](https://github.com/elastic/go-elasticsearch/issues/1251)) ([9255720](https://github.com/elastic/go-elasticsearch/commit/9255720a73c7be21f6bfdc41b385fbd435df7b2f))
* **esutil:** Propagate context timeout while closing bulk indexer ([#1254](https://github.com/elastic/go-elasticsearch/issues/1254)) ([6a0b973](https://github.com/elastic/go-elasticsearch/commit/6a0b9737730c9eedc1aa2814994f0aa95e301dfd))
* Prevent BulkIndexer from silently dropping items on flush failure  ([#1241](https://github.com/elastic/go-elasticsearch/issues/1241)) ([0215eec](https://github.com/elastic/go-elasticsearch/commit/0215eec47f4d04aff480d210d5191b9b8bc9a662))
* **Typed API:** Add field-level nil checks during deserialisation ([#1225](https://github.com/elastic/go-elasticsearch/issues/1225)) ([fc22640](https://github.com/elastic/go-elasticsearch/commit/fc2264050dc7c26694a6f36d33525fc085feb173))
* **Typed API:** Add missing custom UnmarshalJSON methods for types with additional properties ([fc22640](https://github.com/elastic/go-elasticsearch/commit/fc2264050dc7c26694a6f36d33525fc085feb173))

## [9.2.3](https://github.com/elastic/go-elasticsearch/compare/v9.2.2...v9.2.3) (2026-02-11)


### Bug Fixes

* **bulk_indexer:** Enable instrumentation support in bulk index requests ([#1242](https://github.com/elastic/go-elasticsearch/issues/1242)) ([71b0b0d](https://github.com/elastic/go-elasticsearch/commit/71b0b0de0710bec9f6691ec33d00f02ff963d712))
* **esutil:** Avoid duplicate bulk indexer OnError callbacks ([#1250](https://github.com/elastic/go-elasticsearch/issues/1250)) ([8537e89](https://github.com/elastic/go-elasticsearch/commit/8537e89d052468a4108e609fb19b455951aa14bd))
* **esutil:** Propagate context timeout while closing bulk indexer ([#1253](https://github.com/elastic/go-elasticsearch/issues/1253)) ([405af64](https://github.com/elastic/go-elasticsearch/commit/405af64d87c05cb03e0492005d504d3afb47b271))
* Prevent BulkIndexer from silently dropping items on flush failure  ([#1240](https://github.com/elastic/go-elasticsearch/issues/1240)) ([755a9d3](https://github.com/elastic/go-elasticsearch/commit/755a9d32274a620dd79bb5165e0a6d22160b215d))
* **Typed API:** Add field-level nil checks during deserialisation ([#1224](https://github.com/elastic/go-elasticsearch/issues/1224)) ([59f268f](https://github.com/elastic/go-elasticsearch/commit/59f268fed33119c033c630f0b8d9959e4fd93e01))
* **Typed API:** Add missing custom UnmarshalJSON methods for types with additional properties ([59f268f](https://github.com/elastic/go-elasticsearch/commit/59f268fed33119c033c630f0b8d9959e4fd93e01))

## [8.19.3](https://github.com/elastic/go-elasticsearch/compare/v8.19.2...v8.19.3) (2026-02-10)


### Bug Fixes

* **bulk_indexer:** Enable instrumentation support in bulk index requests ([#1244](https://github.com/elastic/go-elasticsearch/issues/1244)) ([55c605e](https://github.com/elastic/go-elasticsearch/commit/55c605efa7251f745d68f63ef3631bc26a34ae90))
* **esutil:** Avoid duplicate bulk indexer OnError callbacks ([#1249](https://github.com/elastic/go-elasticsearch/issues/1249)) ([3f5bf89](https://github.com/elastic/go-elasticsearch/commit/3f5bf89c001fe1b6e66abfb288b22817aeab3214))
* **esutil:** Propagate context timeout while closing bulk indexer ([#1252](https://github.com/elastic/go-elasticsearch/issues/1252)) ([9fe5ea8](https://github.com/elastic/go-elasticsearch/commit/9fe5ea8d2c1d9920ea276c80e447470b6ce65396))
* Prevent BulkIndexer from silently dropping items on flush failure  ([#1239](https://github.com/elastic/go-elasticsearch/issues/1239)) ([b80ae39](https://github.com/elastic/go-elasticsearch/commit/b80ae3928f560e51ec2b24e758fc99bcebf34804))
* **Typed API:** Add field-level nil checks during deserialisation ([#1223](https://github.com/elastic/go-elasticsearch/issues/1223)) ([7f27889](https://github.com/elastic/go-elasticsearch/commit/7f278896f3beb8f8aaa7c8350f7e6ac56894d9c2))
* **Typed API:** Add missing custom UnmarshalJSON methods for types with additional properties ([7f27889](https://github.com/elastic/go-elasticsearch/commit/7f278896f3beb8f8aaa7c8350f7e6ac56894d9c2))

## [9.3.0](https://github.com/elastic/go-elasticsearch/compare/v9.2.1...v9.3.0) (2026-02-04)


### ⚠ BREAKING CHANGES

* Upgrade Go version from 1.23 to 1.24 ([#1137](https://github.com/elastic/go-elasticsearch/issues/1137))
* **API:** API methods and request fields that previously accepted a single string for resource identifiers (e.g., indices, names, IDs, routing, features) now require `[]string`. Corresponding WithX helpers now accept variadic arguments (`...string`).
* **API:** All `ExpandWildcards` request fields were changed from `string` to `[]string`, and `WithExpandWildcards` helpers now accept variadic arguments (`...string`).
* **API:** Routing parameters across document, search, and multi-document APIs were changed from `string` to `[]string`, and related `WithRouting` helpers now accept variadic arguments (`...string`).
* **API:** Duration-based parameters previously expressed as `string` now use `time.Duration` (e.g., KeepAlive, Interval, BucketSpan). Call sites must pass `time.Duration` values.
* **API:** ML APIs using `interface{}` for start/end time parameters now require `string` values, removing support for arbitrary types.
* **API:** Several top-level API methods now require `[]string` instead of `string` for path parameters that support multiple resources (e.g., indices, templates, data streams, transforms, repositories, privileges).
* **API:** MonitoringBulk was refactored: `DocumentType` support was removed, Interval is now `time.Duration`, and required parameters were added explicitly to the method signature.
* **API:** Some WithX functional options changed between single-value and variadic forms to match API behaviour. Existing option usage may require updates.
* **API:** Request struct fields were updated to reflect REST API semantics, including changes from `string` to `[]string` and removal of deprecated fields. Direct struct initialization may require changes.

### Features

* **API:** Introduce strong typing for duration values ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **API:** Support multi-value resource parameters ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **API:** Support multiple resources per request ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **API:** Update APIs to 9.3.0 ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* Expose FlushedMs metric in BulkIndexer ([#1191](https://github.com/elastic/go-elasticsearch/issues/1191)) ([d67d0be](https://github.com/elastic/go-elasticsearch/commit/d67d0be4d940e6bc5425f0e598d058666d4397bf))
* **Typed API:** Add `DenseVectorF32` and `DenseVectorBytes` types, improving indexing performance of dense vectors by up to 3x when used instead of a float32 array ([f543b82](https://github.com/elastic/go-elasticsearch/commit/f543b82ec7b9030042503fe700c1a4da87549444))
* **Typed API:** Update TypedAPI to latest [elasticsearch-specification 9.3.0](https://github.com/elastic/elasticsearch-specification/commit/d82ef79) ([f543b82](https://github.com/elastic/go-elasticsearch/commit/f543b82ec7b9030042503fe700c1a4da87549444))
* Upgrade Go version from 1.23 to 1.24 ([#1137](https://github.com/elastic/go-elasticsearch/issues/1137)) ([05f15eb](https://github.com/elastic/go-elasticsearch/commit/05f15ebe85ae558ae4cb341c8127519a63f29048))


### Bug Fixes

* **API:** Align request structs with Elasticsearch REST spec ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **API:** Align routing parameters with REST API ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **API:** Correct functional option cardinality ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **API:** Modernize MonitoringBulk API ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **API:** Normalize expand_wildcards handling ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **API:** Simplify ML time range parameters ([3c657da](https://github.com/elastic/go-elasticsearch/commit/3c657dad775663ed4aed4c52479a3fcba2f3cb07))
* **esutil:** Handle error from Seek in BulkIndexer.writeBody ([#1162](https://github.com/elastic/go-elasticsearch/issues/1162)) ([ab7b3bb](https://github.com/elastic/go-elasticsearch/commit/ab7b3bb8537adec921ecb97a8b816dcf7dca83cf))
* **Typed API:** Marshal Additional Properties into `json.RawMessage` instead of `any` to avoid loss of precision ([#1147](https://github.com/elastic/go-elasticsearch/issues/1147)) ([e3e61d6](https://github.com/elastic/go-elasticsearch/commit/e3e61d6e3dd446842c5490036a527a1cf642b7c9))

## [9.2.2](https://github.com/elastic/go-elasticsearch/compare/v9.2.1...v9.2.2) (2026-02-04)


### Features

* Expose FlushedMs metric in BulkIndexer ([#1190](https://github.com/elastic/go-elasticsearch/issues/1190)) ([5e2c25a](https://github.com/elastic/go-elasticsearch/commit/5e2c25a39f43b236d25f471e823d90a37409946a))


### Bug Fixes

* **esutil:** Handle error from Seek in BulkIndexer.writeBody ([#1161](https://github.com/elastic/go-elasticsearch/issues/1161)) ([5394405](https://github.com/elastic/go-elasticsearch/commit/539440533c89ff30f08a1354c18851a816ac62b3))
* **Typed API:** Marshal Additional Properties into json.RawMessage instead of any to avoid loss of precision ([#1201](https://github.com/elastic/go-elasticsearch/issues/1201)) ([b5ceeee](https://github.com/elastic/go-elasticsearch/commit/b5ceeee371a6ec51e8c10b44be41702ef758a27c))

## [9.1.2](https://github.com/elastic/go-elasticsearch/compare/v9.1.1...v9.1.2) (2026-02-04)


### Features

* Expose FlushedMs metric in BulkIndexer ([#1189](https://github.com/elastic/go-elasticsearch/issues/1189)) ([b2be5bb](https://github.com/elastic/go-elasticsearch/commit/b2be5bb2f74237ab6c9ab63b370e7f94bbc699f9))


### Bug Fixes

* **Typed API:** Marshal Additional Properties into json.RawMessage instead of any to avoid loss of precision ([#1200](https://github.com/elastic/go-elasticsearch/issues/1200)) ([f32bfca](https://github.com/elastic/go-elasticsearch/commit/f32bfca5859d22932ebfb68e40c7e5ea342c2a25))

## [8.19.2](https://github.com/elastic/go-elasticsearch/compare/v8.19.1...v8.19.2) (2026-02-04)


### Features

* Expose FlushedMs metric in BulkIndexer ([#1188](https://github.com/elastic/go-elasticsearch/issues/1188)) ([9199fa4](https://github.com/elastic/go-elasticsearch/commit/9199fa4c7691b21d1cab21d2a2f4c0d339a04813))


### Bug Fixes

* **esutil:** Handle error from Seek in BulkIndexer.writeBody ([#1160](https://github.com/elastic/go-elasticsearch/issues/1160)) ([cf53b87](https://github.com/elastic/go-elasticsearch/commit/cf53b871a28d808ed8b0da82e6d5cc9d3b0218c8))
* **Typed API:** Marshal Additional Properties into json.RawMessage instead of any to avoid loss of precision ([#1196](https://github.com/elastic/go-elasticsearch/issues/1196)) ([08855c2](https://github.com/elastic/go-elasticsearch/commit/08855c2965d78b331a6249ac4e5e3b7f2cf85b8e))

## [9.2.1](https://github.com/elastic/go-elasticsearch/compare/v9.2.0...v9.2.1) (2025-12-11)


### Features

* Add Close method to BaseClient ([#1075](https://github.com/elastic/go-elasticsearch/issues/1075)) ([3672020](https://github.com/elastic/go-elasticsearch/commit/3672020b623c5bfc4925650e5e2c73dfc4ad3c1c))
* Add queue size multiplier config to BulkIndexer ([#1029](https://github.com/elastic/go-elasticsearch/issues/1029)) ([#1053](https://github.com/elastic/go-elasticsearch/issues/1053)) ([a04e0ba](https://github.com/elastic/go-elasticsearch/commit/a04e0baeff0c820ebfe7f083c6bcdbd3ad6b1497))
* Add support for interceptors in Elasticsearch client ([#1082](https://github.com/elastic/go-elasticsearch/issues/1082)) ([ceed28f](https://github.com/elastic/go-elasticsearch/commit/ceed28f737cb57033bffe0b361963a2a2e3cf8a0))


### Bug Fixes

* Notify items if an error occurs in bulk indexer ([#615](https://github.com/elastic/go-elasticsearch/issues/615)) ([#1059](https://github.com/elastic/go-elasticsearch/issues/1059)) ([845aec3](https://github.com/elastic/go-elasticsearch/commit/845aec33a1b7b104145ba347f71153b4e264e5e5))

## [9.1.1](https://github.com/elastic/go-elasticsearch/compare/v9.1.0...v9.1.1) (2025-12-11)


### Features

* Add Close method to BaseClient ([#1056](https://github.com/elastic/go-elasticsearch/issues/1056)) ([#1074](https://github.com/elastic/go-elasticsearch/issues/1074)) ([10500c7](https://github.com/elastic/go-elasticsearch/commit/10500c7115664038b8129cffc53589837cefb6a9))
* Add queue size multiplier config to BulkIndexer ([#1029](https://github.com/elastic/go-elasticsearch/issues/1029)) ([#1054](https://github.com/elastic/go-elasticsearch/issues/1054)) ([4abd799](https://github.com/elastic/go-elasticsearch/commit/4abd799f95d424c8dc4f9df931ead4f6c8641541))
* Add support for interceptors in Elasticsearch client ([#1081](https://github.com/elastic/go-elasticsearch/issues/1081)) ([793bd97](https://github.com/elastic/go-elasticsearch/commit/793bd97d0446c61ceb4a82e97011e41d61cd9ec1))


### Bug Fixes

* Notify items if an error occurs in bulk indexer ([#615](https://github.com/elastic/go-elasticsearch/issues/615)) ([#1058](https://github.com/elastic/go-elasticsearch/issues/1058)) ([22d2e7c](https://github.com/elastic/go-elasticsearch/commit/22d2e7c6f36b6453a6c566020d38d69c2d4f10a4))

## [8.19.1](https://github.com/elastic/go-elasticsearch/compare/v8.19.0...v8.19.1) (2025-12-12)


### Features

* Add Close method to BaseClient ([#1056](https://github.com/elastic/go-elasticsearch/issues/1056)) ([#1076](https://github.com/elastic/go-elasticsearch/issues/1076)) ([e73cb92](https://github.com/elastic/go-elasticsearch/commit/e73cb926cff6fdd5f1be3bcc6d2f8889587dd9bb))
* Add queue size multiplier config to BulkIndexer ([#1029](https://github.com/elastic/go-elasticsearch/issues/1029)) ([#1055](https://github.com/elastic/go-elasticsearch/issues/1055)) ([cdaf2aa](https://github.com/elastic/go-elasticsearch/commit/cdaf2aa28586ea938230b165487f9489e2039944))
* Add support for interceptors in Elasticsearch client ([#1080](https://github.com/elastic/go-elasticsearch/issues/1080)) ([#1086](https://github.com/elastic/go-elasticsearch/issues/1086)) ([f4bda5f](https://github.com/elastic/go-elasticsearch/commit/f4bda5ff2682c18fee2dc66e4abc85e56b5222a5))


### Bug Fixes

* Notify items if an error occurs in bulk indexer ([#615](https://github.com/elastic/go-elasticsearch/issues/615)) ([#1057](https://github.com/elastic/go-elasticsearch/issues/1057)) ([00b0ac1](https://github.com/elastic/go-elasticsearch/commit/00b0ac19af728ea10bd61571c3dc4de71e6ce130))

## [9.2.0](https://github.com/elastic/go-elasticsearch/compare/v9.1.2...v9.2.0) (2025-10-29)


### API

* Updated APIs to 9.2.0

### Typed API

* Update TypedAPI to latest [elasticsearch-specification 9.2.0](https://github.com/elastic/elasticsearch-specification/commit/d520d9e)

## [9.1.0](https://github.com/elastic/go-elasticsearch/compare/v9.0.1...v9.1.0) (2025-07-31)


### API

* Updated APIs to 9.1.0

### Typed API

* Update TypedAPI to latest [elasticsearch-specification 9.1](https://github.com/elastic/elasticsearch-specification/commit/907d11a)
* This release introduces a new `MethodAPI` used by the `TypedClient` which makes the client friendlier for dead code elimination. 
  Reducing the size of the client when only a subset of the APIs are used. The old `API` structure remains available for backward compatibility, but it is now deprecated.

## [9.0.1](https://github.com/elastic/go-elasticsearch/compare/v9.0.0...v9.0.1) (2025-07-31)


### API

* Updated APIs to 9.0.4

### Typed API

* Update TypedAPI to latest [elasticsearch-specification 9.0](https://github.com/elastic/elasticsearch-specification/commit/e585438)

## [8.19.0](https://github.com/elastic/go-elasticsearch/compare/v8.18.1...v8.19.0) (2025-07-31)


### API

* Updated APIs to 8.19.0

### Typed API

* Update TypedAPI to latest [elasticsearch-specification 8.19](https://github.com/elastic/elasticsearch-specification/commit/470b4b9)

## [8.18.1](https://github.com/elastic/go-elasticsearch/compare/v8.18.0...v8.18.1) (2025-06-17)


* This patch release fixes the broken build found in 8.18.0. If you are using the `TypedClient`, you should update to this version.

## [9.0.0](https://github.com/elastic/go-elasticsearch/compare/v8.19.7...v9.0.0) (2025-04-17)


* The client now requires **Go 1.23** or later.

#### New

* This release introduces an optional package for the `TypedAPI` named `esdsl`.  
  It provides a domain-specific language (DSL) for building Elasticsearch queries in Go.  
  The DSL is designed to simplify query construction, making it easier to build complex queries without writing raw JSON.

```go
// create index
{
    // delete index if exists
    if existsRes, err := es.Indices.Exists("test").IsSuccess(context.Background()); err != nil {
        log.Println(err)
        return
    } else if existsRes {
        if ok, _ := es.Indices.Delete("test").IsSuccess(context.Background()); !ok {
            log.Fatalf("Error deleting index: %v\n", err)
        }
        log.Println("Index deleted:", "test")
    } else {
        log.Println("Index does not exist:", "test")
    }

    mappings := esdsl.NewTypeMapping().
        AddProperty("name", esdsl.NewTextProperty()).
        AddProperty("age", esdsl.NewIntegerNumberProperty())

    createRes, err := es.Indices.Create("test").Mappings(mappings).Do(context.Background())
    if err != nil {
        log.Println(err)
        return
    }

    log.Printf("Index created: %#v\n", createRes)
}

// index document
{
    documents := []Document{
        {"Alice", 30},
        {"Bob", 25},
        {"Charlie", 35},
    }

    bulk := es.Bulk().Index("test")
    for _, document := range documents {
        err := bulk.IndexOp(types.IndexOperation{}, document)
        if err != nil {
            log.Println("Error indexing document:", err)
        }
    }
    bulkRes, err := bulk.Refresh(refresh.Waitfor).Do(context.Background())
    if err != nil {
        log.Println(err)
        return
    }
    if bulkRes.Errors {
        log.Println("Some documents failed to index")
        for _, item := range bulkRes.Items {
            for operationType, responseItem := range item {
                if responseItem.Error != nil {
                    log.Println("Operation:", operationType)
                    log.Println("Response:", responseItem)
                }
            }
        }
    }
    indexedDocs := 0
    for _, item := range bulkRes.Items {
        for _, responseItem := range item {
            if responseItem.Error == nil {
                indexedDocs++
            }
        }
    }

    log.Println("Documents indexed:", indexedDocs)
}

// calculate median age
{
    searchRes, err := es.Search().
        Index("test").
        Size(0).
        AddAggregation("median_age", esdsl.NewPercentilesAggregation().Field("age").Percents(50)).
        Do(context.Background())
    if err != nil {
        log.Println(err)
        return
    }

    if agg, ok := searchRes.Aggregations["median_age"].(*types.TDigestPercentilesAggregate); ok {
        if val, ok := agg.Values.(map[string]interface{})["50.0"]; ok {
            log.Println("Median age:", val)
        }
    }
}

// search documents
{
    matchRes, err := es.Search().
        Index("test").
        Query(esdsl.NewBoolQuery().
            Must(esdsl.NewMatchQuery("name", "Alice")).
            Filter(esdsl.NewNumberRangeQuery("age").Gte(20).Lte(40))).
        Sort(esdsl.NewSortOptions().AddSortOption("age", esdsl.NewFieldSort(sortorder.Asc))).
        Size(10).
        Do(context.Background())
    if err != nil {
        log.Println(err)
        return
    }
    if matchRes.Hits.Total.Value > 0 {
        for _, hit := range matchRes.Hits.Hits {
            doc := Document{}
            err := json.Unmarshal(hit.Source_, &doc)
            if err != nil {
                log.Println("Error unmarshalling document:", err)
                continue
            }
            log.Printf("Document ID: %s, Name: %s, Age: %d\n", *hit.Id_, doc.Name, doc.Age)
        }
    } else {
        log.Println("No documents found")
    }
}
```

### API

* Updated APIs to 9.0.0

### Typed API

* Update APIs to 9.0.0 ([52c473e](https://github.com/elastic/elasticsearch-specification/tree/52c473efb1fb5320a5bac12572d0b285882862fb))

## [8.18.0](https://github.com/elastic/go-elasticsearch/compare/v8.17.1...v8.18.0) (2025-04-17)


* Update `elastictransport` to `8.7.0`.
* Thanks to @zaneli, the `TypedClient` can now be used in the `BulkIndexer`.

### New

* This release adds a `BaseClient` constructor with no attached APIs, allowing it to be used purely as a transport layer instead of a full-featured API client.

```go
baseClient, err := elasticsearch.NewBaseClient(elasticsearch.Config{
    Addresses: []string{
        "http://localhost:9200",
    },
})

if err != nil {
    log.Println(err)
    return
}

res, err := esapi.InfoRequest{
    Pretty:     false,
    Human:      false,
    ErrorTrace: false,
    FilterPath: nil,
    Header:     nil,
    Instrument: baseClient.InstrumentationEnabled(),
}.Do(context.Background(), baseClient)

if err != nil {
    log.Println(err)
    return
}
defer res.Body.Close()
if res.IsError() {
    log.Println("Error response:", res)
    return
}
var infoMap map[string]interface{}
if err := json.NewDecoder(res.Body).Decode(&infoMap); err != nil {
    log.Println("Error parsing response:", err)
    return
}
log.Printf("Elasticsearch version esapi: %s\n", infoMap["version"].(map[string]interface{})["number"])

typedRes, err := info.New(baseClient).Do(context.Background())
if err != nil {
    log.Println(err)
    return
}
log.Printf("Elasticsearch version typedapi: %s\n", typedRes.Version.Int)
```

### API

* Updated APIs to 8.18.0

### Typed API

* Update APIs to 8.18.0 ([f6a370d](https://github.com/elastic/elasticsearch-specification/tree/f6a370d0fba975752c644fc730f7c45610e28f36))

## [8.17.1](https://github.com/elastic/go-elasticsearch/compare/v8.17.0...v8.17.1) (2025-02-11)


* Update elastictransport to 8.6.1 fixes #912 

Thanks to @AkisAya and @jmfrees for their contributions!

## [8.17.0](https://github.com/elastic/go-elasticsearch/compare/v8.16.0...v8.17.0) (2024-12-17)


* Expose BulkIndexer total flushed bytes metric [#914](https://github.com/elastic/go-elasticsearch/pull/914) thanks to @aureleoules

### API

Updated APIs to 8.17.0

### Typed API

Update APIs to latest [elasticsearch-specification 8.17](https://github.com/elastic/elasticsearch-specification/tree/2f823ff6fcaa7f3f0f9b990dc90512d8901e5d64)

## [8.16.0](https://github.com/elastic/go-elasticsearch/compare/v8.15.0...v8.16.0) (2024-11-14)


### API

* `InferenceStreamInference` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/stream-inference-api.html)
* `QueryRulesTest` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/test-query-ruleset.html)
* `Ingest.DeleteIPLocationDatabase` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/delete-ip-location-database-api.html)
* `Ingest.GetIPLocationDatabase` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/get-ip-location-database-api.html)
* `Ingest.PutIPLocationDatabase` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/put-ip-location-database-api.html)

### Typed API

Update APIs to latest [elasticsearch-specification 8.16](https://github.com/elastic/elasticsearch-specification/tree/4fcf747dfafc951e1dcf3077327e3dcee9107db3)

## [8.15.0](https://github.com/elastic/go-elasticsearch/compare/v8.14.0...v8.15.0) (2024-11-14)


### API

* API is generated from the Elasticsearch 8.15.0 specification. 

### Typed API

Update APIs to latest [elasticsearch-specification 8.15](https://github.com/elastic/elasticsearch-specification/tree/19027dbdd366978ccae41842a040a636730e7c10)

## [8.14.0](https://github.com/elastic/go-elasticsearch/compare/v8.13.1...v8.14.0) (2024-06-06)


### API

New APIs:

 * ConnectorUpdateActiveFiltering [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/update-connector-filtering-api.html)
 * ConnectorUpdateFilteringValidation [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/update-connector-filtering-api.html)
 * TextStructureFindFieldStructure [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/find-field-structure.html)
 * TextStructureFindMessageStructure [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/find-message-structure.html)

### Typed API

New APIs:

 * UpdateTrainedModelDeployment [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/update-trained-model-deployment.html)

### Transport
 * Fixed a deadlock in the connection pool https://github.com/elastic/elastic-transport-go/issues/20

## [8.13.1](https://github.com/elastic/go-elasticsearch/compare/v8.13.0...v8.13.1) (2024-04-11)


### Typed API

Update APIs to latest [elasticsearch-specification 8.13](https://github.com/elastic/elasticsearch-specification/tree/5fb8f1ce9c4605abcaa44aa0f17dbfc60497a757)

#### Fixes

This patch release brings a fix to the initialisation of the `Request` in endpoints which would prevent using the shortcuts for fields. 
Canonical`.Request()` method was unaffected.

* `Autoscaling.PutAutoscalingPolicy`
* `Indices.Downsample`
* `Indices.PutSettings`
* `Indices.SimulateTemplate`
* `Inference.PutModel`
* `Logstash.PutPipeline`
* `Ml.ValidateDetector`
* `SearchApplication.Put`

## [8.13.0](https://github.com/elastic/go-elasticsearch/compare/v8.12.1...v8.13.0) (2024-03-27)


### API 

New APIS:

* `ConnectorSecretGet`
* `ConnectorSecretPost`
* `ConnectorSecretPut`
* `ConnectorSecretDelete`
* `ConnectorUpdateIndexName`
* `ConnectorUpdateNative`
* `ConnectorUpdateStatus`
* `ConnectorUpdateAPIKeyDocumentID`
* `ConnectorUpdateServiceDocumentType`


* `EsqlAsyncQuery` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/esql-async-query-api.html)
* `EsqlAsyncQueryGet` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/esql-async-query-get-api.html)
* `ProfilingFlamegraph` [Documentation](https://www.elastic.co/guide/en/observability/current/universal-profiling.html)
* `ProfilingStacktraces` [Documentation](https://www.elastic.co/guide/en/observability/current/universal-profiling.html)
* `TextStructureTestGrokPattern` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/test-grok-pattern.html)
* `Indices.ResolveCluster` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/indices-resolve-cluster-api.html)
* `Security.QueryUser` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-query-user.html)

### Typed API

* `indices.ResolveCluster` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/indices-resolve-cluster-api.html)
* `textstructure.TestGrokPattern` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/test-grok-pattern.html)

Thanks to @pakio, transport now has an optional pool based compression option. https://github.com/elastic/elastic-transport-go/pull/19
And to @tblyler for fixing a very subtle memory leak in the `BulkIndexer`. #797

## [8.12.1](https://github.com/elastic/go-elasticsearch/compare/v8.12.0...v8.12.1) (2024-02-22)


* Fix: ticker memory leak in bulk indexer due to internal flush call resetting the ticker. #797
* Fix: Scroll now uses the body to pass the scroll_id. #785
* Add: generated UnmarshalJSON for Requests to allow injecting payloads using aliases.

Many thanks to @tblyler, @frkntplglu and @HaraldNordgren for their contribution!

## [8.12.0](https://github.com/elastic/go-elasticsearch/compare/v8.11.1...v8.12.0) (2024-01-18)


### Client

#### Golang version

The client now requires Golang version 1.20

#### OpenTelemetry

The client now provides OpenTelemetry integration. This integration can be enabled in the config using the `elasticsearch.NewOpenTelemetryInstrumentation`.
Once set up, the provided `context` will be used to record spans with useful information about the request being made to the server.

More about what you can expect in the [Semantic Conventions for Elasticsearch](https://opentelemetry.io/docs/specs/semconv/database/elasticsearch/).

#### BulkIndexer

`if_seq_no` & `if_primary_term` are now supported thanks to @benjyiw [#783](https://github.com/elastic/go-elasticsearch/pull/783)

### API

* `SimulateIngest`
* `ConnectorCheckIn`
* `ConnectorDelete`
* `ConnectorGet`
* `ConnectorLastSync`
* `ConnectorList`
* `ConnectorPost`
* `ConnectorPut`
* `ConnectorSyncJobCancel`
* `ConnectorSyncJobCheckIn`
* `ConnectorSyncJobDelete`
* `ConnectorSyncJobError`
* `ConnectorSyncJobGet`
* `ConnectorSyncJobList`
* `ConnectorSyncJobPost`
* `ConnectorSyncJobUpdateStats`
* `ConnectorUpdateConfiguration`
* `ConnectorUpdateError`
* `ConnectorUpdateFiltering`
* `ConnectorUpdateName`
* `ConnectorUpdatePipeline`
* `ConnectorUpdateScheduling`

### Typed API

* `Esql.Query` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/esql-rest.html)
* `Fleet.PostSecret`
* `Inference` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/inference-apis.html)
  * `DeleteModel` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/delete-inference-api.html)
  * `GetModel` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/get-inference-api.html)
  * `Inference` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/post-inference-api.html)
  * `PutModel` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/put-inference-api.html)
* `SearchApplication`
  * `GetSettings` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-get-settings.html)
  * `UpdateSettings` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-update-settings.html)

## [8.11.1](https://github.com/elastic/go-elasticsearch/compare/v8.11.0...v8.11.1) (2023-11-27)


### Typed API

* Fix https://github.com/elastic/go-elasticsearch/issues/756 preventing from settings indices in `indices.PutSettings`

## [8.11.0](https://github.com/elastic/go-elasticsearch/compare/v8.10.1...v8.11.0) (2023-11-09)


#### API

**Experimental APIs**

* `EsqlQuery`            [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/esql-query-api.html)
* `InferenceDeleteModel` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/delete-inference-api.html)
* `InferenceGetModel`    [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/get-inference-api.html)
* `InferenceInference`   [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/post-inference-api.html)
* `InferencePutModel`    [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/put-inference-api.html)

#### Typed API

* Mandatory URL parameters are not exposed as functions anymore as they already exist in the constructor.

### New Compatibility Policy

Starting from version `8.12.0`, this library follow the Go language [policy](https://go.dev/doc/devel/release#policy). Each major Go release is supported until there are two newer major releases. For example, Go 1.5 was supported until the Go 1.7 release, and Go 1.6 was supported until the Go 1.8 release.

If you have any questions or concerns, please do not hesitate to reach out to us.

## [8.10.1](https://github.com/elastic/go-elasticsearch/compare/v8.10.0...v8.10.1) (2023-10-12)


### Typed API

Update APIs to latest [elasticsearch-specification 8.10](https://github.com/elastic/elasticsearch-specification/commit/3b09f9d8e90178243f8a340a7bc324aab152c602)

## [8.10.0](https://github.com/elastic/go-elasticsearch/compare/v8.9.0...v8.10.0) (2023-09-13)


### API
**Experimental APIs for internal use**
* `FleetDeleteSecret`
* `FleetGetSecret`
* `FleetPostSecret`

**Exprimental APIs**

`QueryRulesetList`

**Stable APIs**

`Security.GetSettings`
`Security.UpdateSettings`

### Typed API
**Exprimental APIs**

`QueryRuleset.List`

**Technical Preview**
* [QueryRuleSet](https://www.elastic.co/guide/en/elasticsearch/reference/current/query-rules-apis.html)

**Beta**
* [Synonyms](https://www.elastic.co/guide/en/elasticsearch/reference/current/synonyms-apis.html)

## [8.9.0](https://github.com/elastic/go-elasticsearch/compare/v8.8.2...v8.9.0) (2023-07-27)


### API
**New API**

* `Cluster.Info` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/cluster-info.html)

**Experimental APIs**

* `QueryRulesetGet` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/get-query-ruleset.html)
* `QueryRulesetDelete` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/delete-query-ruleset.html)
* `QueryRulesetPut` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/put-query-ruleset.html)
* `SearchApplicationRenderQuery` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/search-application-render-query.html)
* `Security.CreateCrossClusterAPIKey` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-create-cross-cluster-api-key.html)
* `Security.UpdateCrossClusterAPIKey` [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-update-cross-cluster-api-key.html)

### Typed API

* Propagated request fields towards the endpoint for ease of access, taking priority over same-name query string fields.
* Added a stub for Do methods on endpoints that only support a boolean response such as `core.exists`. 
* NDJSON endpoints support with custom serialization like `core.bulk`.
* Link to endpoints documentation in API index to better display and ease of use.

**fixes**

* Fixed a deserialization issue for `Property` & `Analyzer` #696

## [8.8.2](https://github.com/elastic/go-elasticsearch/compare/v8.8.0...v8.8.2) (2023-07-05)


### Typed API

 * Fixed deserialization for `Suggest` in search responses.
 * Fixed double-quoted strings in deserialization for unions normalized as string. #684
 * Fixed handling of `core.Get` response when the index did not exist. #678

## [8.8.0](https://github.com/elastic/go-elasticsearch/compare/v8.7.1...v8.8.0) (2023-05-25)


### API

**New APIs**

* `Watcher.GetSettings` Documentation: https://www.elastic.co/guide/en/elasticsearch/reference/8.8/watcher-api-get-settings.html
* `Watcher.UpdateSettings` Documentation: https://www.elastic.co/guide/en/elasticsearch/reference/8.8/watcher-api-update-settings.html

**Experimental APIs**

* `ML.DeleteDataLifecycle` Documentation: https://www.elastic.co/guide/en/elasticsearch/reference/8.8/dlm-delete-lifecycle.html
* `ML.ExplainDataLifecycle` Documentation: https://www.elastic.co/guide/en/elasticsearch/reference/8.8/dlm-explain-lifecycle.html
* `ML.GetDataLifecycle` Documentation: https://www.elastic.co/guide/en/elasticsearch/reference/8.8/dlm-get-lifecycle.html
* `ML.PutDataLifecycle` Documentation: https://www.elastic.co/guide/en/elasticsearch/reference/8.8/dlm-put-lifecycle.html

* `SearchApplications` https://www.elastic.co/guide/en/elasticsearch/reference/8.8/search-application-apis.html

## [8.7.1](https://github.com/elastic/go-elasticsearch/compare/v8.7.0...v8.7.1) (2023-05-02)


### Typed API

* This release include fixes for responses deserialization. [#654](https://github.com/elastic/go-elasticsearch/issues/654) [#655](https://github.com/elastic/go-elasticsearch/issues/655)

## [8.7.0](https://github.com/elastic/go-elasticsearch/compare/v8.6.0...v8.7.0) (2023-03-30)


### API

* `ML.DeleteJob`: Added `WithDeleteUserAnnotations`. Should annotations added by the user be deleted.
* `ML.ResetJob`: Added `WithDeleteUserAnnotations`. Should annotations added by the user be deleted.
* `ML.StartTrainedModelDeployment`: Added `WithPriority`. The deployment priority.
* `TransformGetTransformStats`: Added `WithTimeout`. Controls the time to wait for the stats.
* `TransformStartTransform`: Added `WithFrom`. Restricts the set of transformed entities to those changed after this time.

**New APIs**

`TransformScheduleNowTransform` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/8.7/schedule-now-transform.html).
`HealthReport` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/8.7/health-api.html).

### Typed API

* Inclusion of responses structures.

**Changes**

* `Do` method on endpoints now return a typed response, one per endpoint.
* `Perform` method added on endpoints, returns `http.Response` as did `Do`.
* Elasticsearch exceptions are now handled as `types.ElasticsearchError` with `.As` and `.Is` methods.
* `.Raw` now takes a reader as input.
* User defined values such as `_source` in `Hits` are now `json.RawMessage` to highlight they later deserializable nature.  

[AdditionalProperties](https://github.com/elastic/elasticsearch-specification/blob/main/docs/behaviors.md#additionalproperties--additionalproperty), like the ones found in multi-bucket aggregations, are not yet supported.

## [8.6.0](https://github.com/elastic/go-elasticsearch/compare/v8.5.0...v8.6.0) (2023-01-11)


### API

* `ML.StartTrainedModelDeployment`: Added `WithPriority`

**New APIs**
* `ML.UpdateTrainedModelDeployment`: Updates certain properties of trained model deployment.


### Client
**BulkIndexer**

Improvements were made to the BulkIndexer memory usage to allow better handling under burst use cases. Thanks to @christos68k and @rockdaboot !

## [8.5.0](https://github.com/elastic/go-elasticsearch/compare/v8.4.0...v8.5.0) (2022-11-17)


### API

* `ML.StartTrainedModelDeployment`: Description of `NumberOfAllocations` has been changed in "The total number of allocations this model is assigned across machine learning nodes".
* `Security.GetAPIKey`: Added `WithLimitedBy` boolean parameter. Flag to show the limited-by role descriptors of API Keys.
* `Security.GetUser`: Added `WithProfileUID` boolean parameter. Flag to retrieve profile uid (if exists) associated to the user.
* `Security.GetUserProfile`: Changed the description of uid parameter, a comma-separated list of unique identifier for user profiles.
* `Security.QueryAPIKeys`: Added `WithLimitedBy` boolean parameter. Flag to show the limited-by role descriptors of API Keys.
* `TextStructureFindStructure`: Added `EcsCompatibility` string parameter. Optional parameter to specify the compatibility mode with ECS Grok patterns - may be either 'v1' or 'disabled'.

**Promoted to stable**

* `ML.InferTrainedModel`
* `ML.PutTrainedModelDefinitionPart`
* `ML.PutTrainedModelVocabulary`
* `ML.StartTrainedModelDeployment`
* `ML.StopTrainedModelDeployment`
* `Security.activateUserProfile`
* `Security.DisableUserProfile`
* `Security.EnableUserProfile`
* `Security.GetUserProfile`
* `Security.HasPrivilegesUserProfile`
* `Security.SuggestUserProfiles`
* `Security.UpdateUserProfileData`

**New APIs**

* `ML.ClearTrainedModelDeploymentCache` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/clear-trained-model-deployment-cache.html).
* `Security.BulkUpdateAPIKeys` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-bulk-update-api-keys.html).
* `Indices.Downsample` (Experimental API) [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/xpack-rollup.html)

### Typed API

Following multiple feedbacks we decided to remove the builder API for the type tree.

In its place, work has started to further simplify the type tree by removing redundant type aliases. The API also now comes with a helper package named `some` that allows to call for inline pointers on primitive types.

In addition, a bug was fixed preventing the use of wildcards in index names, and enums are now extensible by default.

The Typed API remains in `alpha` stage while its development continues.

## [8.4.0](https://github.com/elastic/go-elasticsearch/compare/v8.4.0-alpha.2...v8.4.0) (2022-08-24)


### API

* `get`, `mget` and `search` added `force_synthetic_source`: Should this request force synthetic _source? Use this to test if the mapping supports synthetic _source and to get a sense of the worst case performance. Fetches with this enabled will be slower the enabling synthetic source natively in the index.
* `ML.StartTrainedModelDeployment` added `cache_size`: A byte-size value for configuring the inference cache size. For example, 20mb.
* `Snapshot.Get` added `sort`, `size`, `order`, `from_sort_value`, `after`, `offset` and `slm_policy_filter`. More on these in the [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/8.4/get-snapshot-api.html).

**New API**

* `Security.UpdateAPIKey` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/8.4/security-api-update-api-key.html).

### Typed API

As highlighted in the release not for the 8.4.0-alpha.1, this release marks the beginning of the newly arrived `TypedClient`.

This new API is still in `alpha` stage and will be release alongside the existing `esapi`.

A few examples of standard use-cases can be found in the [TypedAPI section of the documentation](https://www.elastic.co/guide/en/elasticsearch/client/go-api/master/typedapi.html).

## [8.4.0-alpha.2](https://github.com/elastic/go-elasticsearch/compare/v8.4.0-alpha.1...v8.4.0-alpha.2) (2022-08-18)


This second prerelease of the 8.4.0 updates the API for the client and fixes the serialization for types using [additional properties](https://github.com/elastic/elasticsearch-specification/blob/main/docs/behaviors.md#additionalproperties--additionalproperty).

## [8.4.0-alpha.1](https://github.com/elastic/go-elasticsearch/compare/v8.3.0...v8.4.0-alpha.1) (2022-07-13)


This prerelease introduces a new typed API generated from the [elasticsearch-specification](https://github.com/elastic/elasticsearch-specification). This generation from the common specification allows us to provide a complete API which uses an exhaustive hierarchy of types  reflecting the possibilities given by Elasticsearch. 

This new API is the next iteration of the Go client for Elasticsearch, it now lives alongside the existing API, it is in `alpha` state and will gain features over time and releases.

### What's new

The `TypedClient` is built around a fluent builder for easier request creation and a collection of structures and helpers that mimics as closely as possible the Elasticsearch JSON API.

As a first example, here is a search request:
```go
cfg := elasticsearch.Config{
	// Define your configuration
}
es, _ := elasticsearch.NewTypedClient(cfg)
res, err := es.Search().
    Index("index_name").
    Request(&search.Request{
        Query: &types.QueryContainer{
            Match: map[types.Field]types.MatchQuery{
                "name": {Query: "Foo"},
            },
        },
    },
    ).Do(context.Background())
```

The `Request` uses the structures found in the `typedapi/types` package which will lead you along the possibilities. A builder for each structure that allows easier access and declaration is also provided.

More on the specifics and a few examples of standard use-cases can be found in the [TypedAPI section of the documentation](https://www.elastic.co/guide/en/elasticsearch/client/go-api/master/typedapi.html).

### Limitations

While most of the endpoints are covered, a few points are still being worked on and will be part of future releases:

* NDJSON endpoints: `bulk`, `msearch`, `msearch_template`, `ML.post_data`, `find_structure`, to name a few.
* Response and Errors structures with deserialization.

### Transport & config

While being different, the new API uses all the existing layers that were built so far, `elastic-transport-go` remains the preferred transport and all your configuration and credentials applies, same as before.

### Feedback

Feedback is very welcome, play with it, use it, let us know what you think!

## [8.3.0](https://github.com/elastic/go-elasticsearch/compare/v8.2.0...v8.3.0) (2022-06-28)


### API

* `ML.InferTrainedModelDeployment` renamed to `InferTrainedModel`
* `ML.PreviewDatafeed` has two new parameters, `start` and `end`. [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/8.3/ml-preview-datafeed.html)
* `ML.StartTrainedModelDeployment` has three new parameters, `number_of_allocations`, `threads_per_allocation` and `queue_capacity`. [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/start-trained-model-deployment.html)
* `Cluster.DeleteVotingConfigExclusions` has a new `master_timeout` parameter.
* `Cluster.PostVotingConfigExclusions` has a new `master_timeout` parameter.
* `Snapshot.Get` has a new `index_names` parameters (boolean). Whether to include the name of each index in the snapshot. Defaults to true.

**New APIs**

* `Security.HasPrivilegesUserProfile` (Experimental API) [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-has-privileges-user-profile.html)

## [8.2.0](https://github.com/elastic/go-elasticsearch/compare/v8.1.0...v8.2.0) (2022-05-04)


### Client

* Fixed a serialisation error for `retry_on_conflict` in the BulkIndexer. Thanks to @lpflpf for the help!
* Fixed a concurrent map error in the BulkIndexer when custom headers are applied. Thanks to @chzhuo for the contribution! 

### API

**New APIs**

* `Cat.ComponentTemplates`
* `ML.GetMemoryStats` [documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/get-ml-memory.html)

* `Security.activateUserProfile` (Experimental API) [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-activate-user-profile.html)
* `Security.disableUserProfile` (Experimental API) [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/security-api-disable-user-profile.html)
* `Security.enableUserProfile` (Experimental API) [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/security-api-enable-user-profile.html)
* `Security.getUserProfile` (Experimental API) [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-get-user-profile.html)
* `Security.suggestUserProfiles` (Experimental API) [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/master/security-api-suggest-user-profile.html)
* `Security.updateUserProfileData` (Experimental API) [Documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api-update-user-profile-data.html)

## [8.1.0](https://github.com/elastic/go-elasticsearch/compare/v8.0.0...v8.1.0) (2022-03-09)


### API

 * API is generated from the Elasticsearch 8.1.0 specification.

**New parameters**

* `WithWaitForCompletion` for `Indices.Forcemerge` 
* `WithFeatures` for `Indices.Get`
* `WithForce` for `ML.DeleteTrainedModel`

**New APIs**

* `OidcAuthenticate`, `OidcLogout` and `OidcPrepareAuthentication` [see documentation](https://www.elastic.co/guide/en/elasticsearch/reference/current/security-api.html#security-openid-apis)
* `TransformResetTransform`

## [8.0.0](https://github.com/elastic/go-elasticsearch/releases/tag/v8.0.0) (2022-02-10)


### Client

 * The client now uses `elastic-transport-go` dependency which lives in its [own repository](https://github.com/elastic/elastic-transport-go/).
 * With the knewly extracted transport, the `retryOnTimeout` has been replaced with a `retryOnError` callback. This allows to select more finely which error should be retried by the client.
 * `BulkIndexerItem` `Body` field is now an `io.ReadSeeker` allowing reread without increasing memory consumption.
 * `BulkIndexerItem` know correctly uses the `routing` property instead of the deprecated `_routing`.

### API

 * API is generated from the Elasticsearch 8.0.0 specification.
