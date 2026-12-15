[**vkCmdWriteMicromapsPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteMicromapsPropertiesEXT.html) — Write micromap result parameters to query results.

To query [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) size parameters call:

```c
// Provided by VK_EXT_opacity_micromap
void vkCmdWriteMicromapsPropertiesEXT(
    VkCommandBuffer commandBuffer,
    uint32_t micromapCount,
    const VkMicromapEXT* pMicromaps,
    VkQueryType queryType,
    VkQueryPool queryPool,
    uint32_t firstQuery);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `micromapCount` is the count of micromaps for which to query the property.
- `pMicromaps` is a pointer to an array of existing previously built micromaps.
- `queryType` is a [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) value specifying the type of queries managed by the pool.
- `queryPool` is the query pool that will manage the results of the query.
- `firstQuery` is the first query index within the query pool that will contain the `micromapCount` number of results.

## Description

Accesses to any of the micromaps listed in `pMicromaps` **must** be [synchronized](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies) with the [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) [pipeline stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-pipeline-stages) and an [access type](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types) of [VK\_ACCESS\_2\_MICROMAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html).

- If `queryType` is [VK\_QUERY\_TYPE\_MICROMAP\_SERIALIZATION\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html), then the value written out is the number of bytes required by a serialized micromap.
- If `queryType` is [VK\_QUERY\_TYPE\_MICROMAP\_COMPACTED\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html), then the value written out is the number of bytes required by a compacted micromap.

### Valid Usage

- `queryPool` **must** have been created with a `queryType` matching `queryType`
- All queries used by this command **must** be *unavailable*
- The `buffer` used to create each micromap in `pMicromaps` **must** be bound to device memory
- The sum of `firstQuery` plus `micromapCount` **must** be less than or equal to the number of queries in `queryPool`
- All micromaps in `pMicromaps` **must** have been constructed prior to the execution of this command on the device

<!--THE END-->

- All micromaps in `pMicromaps` **must** have been constructed with [VK\_BUILD\_MICROMAP\_ALLOW\_COMPACTION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagBitsEXT.html) if `queryType` is [VK\_QUERY\_TYPE\_MICROMAP\_COMPACTED\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- `queryType` **must** be [VK\_QUERY\_TYPE\_MICROMAP\_COMPACTED\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html), or [VK\_QUERY\_TYPE\_MICROMAP\_SERIALIZATION\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdWriteMicromapsPropertiesEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html), [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html), [VkQueryType](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
