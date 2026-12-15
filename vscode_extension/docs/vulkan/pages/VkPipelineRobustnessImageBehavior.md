[**VkPipelineRobustnessImageBehavior**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehavior.html) — Enum controlling the robustness of image accesses in a pipeline stage

Possible values of the `images` member of [VkPipelineRobustnessCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessCreateInfo.html) are:

```c
// Provided by VK_VERSION_1_4
typedef enum VkPipelineRobustnessImageBehavior {
    VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_DEVICE_DEFAULT = 0,
    VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_DISABLED = 1,
    VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_ROBUST_IMAGE_ACCESS = 2,
    VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_ROBUST_IMAGE_ACCESS_2 = 3,
  // Provided by VK_EXT_pipeline_robustness
    VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_DEVICE_DEFAULT_EXT = VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_DEVICE_DEFAULT,
  // Provided by VK_EXT_pipeline_robustness
    VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_DISABLED_EXT = VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_DISABLED,
  // Provided by VK_EXT_pipeline_robustness
    VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_ROBUST_IMAGE_ACCESS_EXT = VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_ROBUST_IMAGE_ACCESS,
  // Provided by VK_EXT_pipeline_robustness
    VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_ROBUST_IMAGE_ACCESS_2_EXT = VK_PIPELINE_ROBUSTNESS_IMAGE_BEHAVIOR_ROBUST_IMAGE_ACCESS_2,
} VkPipelineRobustnessImageBehavior;
```

```c
// Provided by VK_EXT_pipeline_robustness
// Equivalent to VkPipelineRobustnessImageBehavior
typedef VkPipelineRobustnessImageBehavior VkPipelineRobustnessImageBehaviorEXT;
```

## Description

- [VK\_PIPELINE\_ROBUSTNESS\_IMAGE\_BEHAVIOR\_DEVICE\_DEFAULT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html) specifies that [out of bounds](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-execution-memory-access-bounds) image accesses follow the behavior of robust image access features enabled for the device.
- [VK\_PIPELINE\_ROBUSTNESS\_IMAGE\_BEHAVIOR\_DISABLED](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html) specifies that image accesses **must** not be [out of bounds](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-execution-memory-access-bounds).
- [VK\_PIPELINE\_ROBUSTNESS\_IMAGE\_BEHAVIOR\_ROBUST\_IMAGE\_ACCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html) specifies that image accesses conform to [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-image-access](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-image-access) guarantees.
- [VK\_PIPELINE\_ROBUSTNESS\_IMAGE\_BEHAVIOR\_ROBUST\_IMAGE\_ACCESS\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html) specifies that image accesses conform to [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-image-access2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-robust-image-access2) guarantees.

## See Also

[VK\_EXT\_pipeline\_robustness](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_robustness.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkPhysicalDevicePipelineRobustnessProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineRobustnessProperties.html), [VkPhysicalDeviceVulkan14Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan14Properties.html), [VkPipelineRobustnessCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessCreateInfo.html)
