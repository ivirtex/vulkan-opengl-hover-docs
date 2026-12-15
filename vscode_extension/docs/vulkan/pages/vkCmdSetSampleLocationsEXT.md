[**vkCmdSetSampleLocationsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetSampleLocationsEXT.html) — Set sample locations dynamically for a command buffer

To [dynamically set](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-dynamic-state) the sample locations used for rasterization, call:

```c
// Provided by VK_EXT_sample_locations
void vkCmdSetSampleLocationsEXT(
    VkCommandBuffer commandBuffer,
    const VkSampleLocationsInfoEXT* pSampleLocationsInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pSampleLocationsInfo` is the sample locations state to set.

## Description

This command sets the custom sample locations for subsequent drawing commands when drawing using [shader objects](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-objects), or when the graphics pipeline is created with [VK\_DYNAMIC\_STATE\_SAMPLE\_LOCATIONS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) set in [VkPipelineDynamicStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDynamicStateCreateInfo.html)::`pDynamicStates`, and when the [VkPipelineSampleLocationsStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineSampleLocationsStateCreateInfoEXT.html)::`sampleLocationsEnable` property of the bound graphics pipeline is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). Otherwise, this state is specified by the [VkPipelineSampleLocationsStateCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineSampleLocationsStateCreateInfoEXT.html)::`sampleLocationsInfo` values used to create the currently active pipeline.

### Valid Usage

- If [VkPhysicalDeviceSampleLocationsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSampleLocationsPropertiesEXT.html)::`variableSampleLocations` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) then the current render pass **must** have been begun by specifying a [VkRenderPassSampleLocationsBeginInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSampleLocationsBeginInfoEXT.html) structure whose `pPostSubpassSampleLocations` member contains an element with a `subpassIndex` matching the current subpass index and the `sampleLocationsInfo` member of that element **must** match the sample locations state pointed to by `pSampleLocationsInfo`

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdSetSampleLocationsEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_sample\_locations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sample_locations.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkSampleLocationsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleLocationsInfoEXT.html)
