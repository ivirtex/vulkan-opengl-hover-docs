[**VkQueryPoolCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html) — Structure specifying parameters of a newly created query pool

The `VkQueryPoolCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkQueryPoolCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkQueryPoolCreateFlags flags;
    VkQueryType queryType;
    uint32_t queryCount;
    VkQueryPipelineStatisticFlags pipelineStatistics;
} VkQueryPoolCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkQueryPoolCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlagBits.html).
- `queryType` is a [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) value specifying the type of queries managed by the pool.
- `queryCount` is the number of queries managed by the pool.
- `pipelineStatistics` is a bitmask of [VkQueryPipelineStatisticFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlagBits.html) specifying which counters will be returned in queries on the new pool, as described below in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-pipestats](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-pipestats). `pipelineStatistics` is ignored if `queryType` is not [VK\_QUERY\_TYPE\_PIPELINE\_STATISTICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html).

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkQueryPipelineStatisticFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPipelineStatisticFlags.html), [VkQueryPoolCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateFlags.html), [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateQueryPool.html)
