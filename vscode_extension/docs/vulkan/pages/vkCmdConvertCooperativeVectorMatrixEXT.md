[**vkCmdConvertCooperativeVectorMatrixEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdConvertCooperativeVectorMatrixEXT.html) — Convert a cooperative vector matrix from one layout and type to another

To convert a matrix to another layout and type, call:

```c
// Provided by VK_EXT_cooperative_vector
void vkCmdConvertCooperativeVectorMatrixEXT(
    VkCommandBuffer commandBuffer,
    uint32_t infoCount,
    const VkConvertCooperativeVectorMatrixInfoEXT* pInfos);
```

```c
// Provided by VK_NV_cooperative_vector
// Equivalent to vkCmdConvertCooperativeVectorMatrixEXT
void vkCmdConvertCooperativeVectorMatrixNV(
    VkCommandBuffer commandBuffer,
    uint32_t infoCount,
    const VkConvertCooperativeVectorMatrixInfoEXT* pInfos);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `infoCount` is the number of layout conversions to perform.
- `pInfos` is a pointer to an array of [VkConvertCooperativeVectorMatrixInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoEXT.html) structures containing information about the layout conversion.

## Description

This command does the same conversions as [vkConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkConvertCooperativeVectorMatrixEXT.html), but executes on the device. One conversion is performed for each of the `infoCount` elements of `pInfos`.

This command’s execution is synchronized using [VK\_PIPELINE\_STAGE\_2\_CONVERT\_COOPERATIVE\_VECTOR\_MATRIX\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html).

### Valid Usage

- For each element of `pInfos`, `srcData.deviceAddress` **must** be a valid [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
- For each element of `pInfos`, `dstData.deviceAddress` **must** be a valid [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html)
- For each element of `pInfos`, `srcData.deviceAddress` **must** be 64 byte aligned
- For each element of `pInfos`, `dstData.deviceAddress` **must** be 64 byte aligned
- For each element of `pInfos`, `srcSize` **must** be large enough to contain the source matrix, based either on the standard matrix layout or based on the size filled out by [vkConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkConvertCooperativeVectorMatrixEXT.html)
- For each element of `pInfos`, the value pointed to by `pDstSize` **must** be large enough to contain the destination matrix, based either on the standard matrix layout or based on the size filled out by [vkConvertCooperativeVectorMatrixEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkConvertCooperativeVectorMatrixEXT.html)
- Memory accessed by the sources and destinations of all of the conversions **must** not overlap

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdConvertCooperativeVectorMatrixEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html), [VK\_NV\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_vector.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkConvertCooperativeVectorMatrixInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkConvertCooperativeVectorMatrixInfoEXT.html)
