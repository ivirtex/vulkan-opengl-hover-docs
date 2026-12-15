[**VkVideoInlineQueryInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoInlineQueryInfoKHR.html) — Structure specifying inline query information for video coding commands

The `VkVideoInlineQueryInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_video_maintenance1
typedef struct VkVideoInlineQueryInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkQueryPool queryPool;
    uint32_t firstQuery;
    uint32_t queryCount;
} VkVideoInlineQueryInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `queryPool` is `VK_NULL_HANDLE` or a valid handle to a [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html) object that will manage the results of the queries.
- `firstQuery` is the query index within the query pool that will contain the query results for the first video coding operation. The query results of subsequent video coding operations will be contained by subsequent query indices.
- `queryCount` is the number of queries to execute.

  > In practice, if `queryPool` is not `VK_NULL_HANDLE`, then `queryCount` will always have to match the number of video coding operations issued by the video coding command this structure is specified to, meaning that using inline queries in a video coding command will always execute a query for each issued video coding operation.

## Description

This structure **can** be included in the `pNext` chain of the input parameter structure of video coding commands.

- In the `pNext` chain of the `pDecodeInfo` parameter of the [vkCmdDecodeVideoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecodeVideoKHR.html) command to execute a query for each video decode operation issued by the command.
- In the `pNext` chain of the `pEncodeInfo` parameter of the [vkCmdEncodeVideoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEncodeVideoKHR.html) command to execute a query for each video encode operation issued by the command.

### Valid Usage

- If `queryPool` is not `VK_NULL_HANDLE`, then `firstQuery` **must** be less than the number of queries in `queryPool`
- If `queryPool` is not `VK_NULL_HANDLE`, then the sum of `firstQuery` and `queryCount` **must** be less than or equal to the number of queries in `queryPool`

## See Also

[VK\_KHR\_video\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_video_maintenance1.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
