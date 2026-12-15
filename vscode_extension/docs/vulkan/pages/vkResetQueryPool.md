[**vkResetQueryPool**](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetQueryPool.html) — Reset queries in a query pool

To reset a range of queries in a query pool on the host, call:

```c
// Provided by VK_VERSION_1_2
void vkResetQueryPool(
    VkDevice device,
    VkQueryPool queryPool,
    uint32_t firstQuery,
    uint32_t queryCount);
```

```c
// Provided by VK_EXT_host_query_reset
// Equivalent to vkResetQueryPool
void vkResetQueryPoolEXT(
    VkDevice device,
    VkQueryPool queryPool,
    uint32_t firstQuery,
    uint32_t queryCount);
```

## Parameters

- `device` is the logical device that owns the query pool.
- `queryPool` is the handle of the query pool managing the queries being reset.
- `firstQuery` is the initial query index to reset.
- `queryCount` is the number of queries to reset.

## Description

This command sets the status of query indices \[`firstQuery`, `firstQuery` + `queryCount` - 1] to unavailable.

If `queryPool` is [VK\_QUERY\_TYPE\_PERFORMANCE\_QUERY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) this command sets the status of query indices \[`firstQuery`, `firstQuery` + `queryCount` - 1] to unavailable for each pass.

### Valid Usage

- `firstQuery` **must** be less than the number of queries in `queryPool`
- The sum of `firstQuery` and `queryCount` **must** be less than or equal to the number of queries in `queryPool`

<!--THE END-->

- The [`hostQueryReset`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-hostQueryReset) feature **must** be enabled
- Submitted commands that refer to the range specified by `firstQuery` and `queryCount` in `queryPool` **must** have completed execution
- The range of queries specified by `firstQuery` and `queryCount` in `queryPool` **must** not be in use by calls to [vkGetQueryPoolResults](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueryPoolResults.html) or `vkResetQueryPool` in other threads

## See Also

[VK\_EXT\_host\_query\_reset](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_query_reset.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html)
