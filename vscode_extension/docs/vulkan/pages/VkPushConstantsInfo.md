[**VkPushConstantsInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfo.html) — Structure specifying a push constant update operation

The `VkPushConstantsInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPushConstantsInfo {
    VkStructureType sType;
    const void* pNext;
    VkPipelineLayout layout;
    VkShaderStageFlags stageFlags;
    uint32_t offset;
    uint32_t size;
    const void* pValues;
} VkPushConstantsInfo;
```

```c
// Provided by VK_KHR_maintenance6
// Equivalent to VkPushConstantsInfo
typedef VkPushConstantsInfo VkPushConstantsInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `layout` is the pipeline layout used to program the push constant updates. If the [`dynamicPipelineLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicPipelineLayout) feature is enabled, `layout` **can** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) and the layout **must** be specified by chaining a [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html) structure off the `pNext`.
- `stageFlags` is a bitmask of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) specifying the shader stages that will use the push constants in the updated range.
- `offset` is the start offset of the push constant range to update, in units of bytes.
- `size` is the size of the push constant range to update, in units of bytes.
- `pValues` is a pointer to an array of `size` bytes containing the new push constant values.

### Valid Usage

- For each byte in the range specified by `offset` and `size` and for each shader stage in `stageFlags`, there **must** be a push constant range in `layout` that includes that byte and that stage
- For each byte in the range specified by `offset` and `size` and for each push constant range that overlaps that byte, `stageFlags` **must** include all stages in that push constant range’s [VkPushConstantRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantRange.html)::`stageFlags`
- `offset` **must** be a multiple of `4`
- `size` **must** be a multiple of `4`
- `offset` **must** be less than `VkPhysicalDeviceLimits`::`maxPushConstantsSize`
- `size` **must** be less than or equal to `VkPhysicalDeviceLimits`::`maxPushConstantsSize` minus `offset`

<!--THE END-->

- If the [`dynamicPipelineLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicPipelineLayout) feature is not enabled, `layout` **must** be a valid [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) handle
- If `layout` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), the `pNext` chain **must** include a valid [VkPipelineLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayoutCreateInfo.html) structure

## See Also

[VK\_KHR\_maintenance6](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance6.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdPushConstants2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushConstants2.html), [vkCmdPushConstants2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushConstants2.html)
