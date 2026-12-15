[**VkQueryPool**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html) — Opaque handle to a query pool object

Queries are managed using *query pool* objects. Each query pool is a collection of a specific number of queries of a particular type.

Query pools are represented by `VkQueryPool` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkQueryPool)
```
