[**VkPipelineRobustnessBufferBehavior**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehavior.html) — Enum controlling the robustness of buffer accesses in a pipeline stage

Possible values of the `storageBuffers`, `uniformBuffers`, and `vertexInputs` members of [VkPipelineRobustnessCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessCreateInfo.html) are:

```c
// Provided by VK_VERSION_1_4
typedef enum VkPipelineRobustnessBufferBehavior {
    VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_DEVICE_DEFAULT = 0,
    VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_DISABLED = 1,
    VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_ROBUST_BUFFER_ACCESS = 2,
    VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_ROBUST_BUFFER_ACCESS_2 = 3,
  // Provided by VK_EXT_pipeline_robustness
    VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_DEVICE_DEFAULT_EXT = VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_DEVICE_DEFAULT,
  // Provided by VK_EXT_pipeline_robustness
    VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_DISABLED_EXT = VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_DISABLED,
  // Provided by VK_EXT_pipeline_robustness
    VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_ROBUST_BUFFER_ACCESS_EXT = VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_ROBUST_BUFFER_ACCESS,
  // Provided by VK_EXT_pipeline_robustness
    VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_ROBUST_BUFFER_ACCESS_2_EXT = VK_PIPELINE_ROBUSTNESS_BUFFER_BEHAVIOR_ROBUST_BUFFER_ACCESS_2,
} VkPipelineRobustnessBufferBehavior;
```

```c
// Provided by VK_EXT_pipeline_robustness
// Equivalent to VkPipelineRobustnessBufferBehavior
typedef VkPipelineRobustnessBufferBehavior VkPipelineRobustnessBufferBehaviorEXT;
```

## Description

- [VK\_PIPELINE\_ROBUSTNESS\_BUFFER\_BEHAVIOR\_DEVICE\_DEFAULT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html) specifies that [out of bounds](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-execution-memory-access-bounds) buffer accesses follow the behavior of robust buffer access features enabled for the device.
- [VK\_PIPELINE\_ROBUSTNESS\_BUFFER\_BEHAVIOR\_DISABLED](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html) specifies that buffer accesses **must** not be [out of bounds](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-execution-memory-access-bounds).
- [VK\_PIPELINE\_ROBUSTNESS\_BUFFER\_BEHAVIOR\_ROBUST\_BUFFER\_ACCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html) specifies that buffer accesses conform to [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-buffer-access](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-buffer-access) guarantees.
- [VK\_PIPELINE\_ROBUSTNESS\_BUFFER\_BEHAVIOR\_ROBUST\_BUFFER\_ACCESS\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html) specifies that buffer accesses conform to [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-buffer-access2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-buffer-access2) guarantees.

## See Also

[VK\_EXT\_pipeline\_robustness](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_robustness.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkPhysicalDevicePipelineRobustnessProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineRobustnessProperties.html), [VkPhysicalDeviceVulkan14Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan14Properties.html), [VkPipelineRobustnessCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessCreateInfo.html)
