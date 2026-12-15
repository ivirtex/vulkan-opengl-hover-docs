[**VkTraceRaysIndirectCommandKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTraceRaysIndirectCommandKHR.html) — Structure specifying the parameters of an indirect ray tracing command

The `VkTraceRaysIndirectCommandKHR` structure is defined as:

```c
// Provided by VK_KHR_ray_tracing_pipeline
typedef struct VkTraceRaysIndirectCommandKHR {
    uint32_t width;
    uint32_t height;
    uint32_t depth;
} VkTraceRaysIndirectCommandKHR;
```

## Members

- `width` is the width of the ray trace query dimensions.
- `height` is the height of the ray trace query dimensions.
- `depth` is the depth of the ray trace query dimensions.

## Description

The members of `VkTraceRaysIndirectCommandKHR` have the same meaning as the similarly named parameters of [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html).

### Valid Usage

- `width` **must** be less than or equal to `VkPhysicalDeviceLimits`::`maxComputeWorkGroupCount`\[0] × `VkPhysicalDeviceLimits`::`maxComputeWorkGroupSize`\[0]
- `height` **must** be less than or equal to `VkPhysicalDeviceLimits`::`maxComputeWorkGroupCount`\[1] × `VkPhysicalDeviceLimits`::`maxComputeWorkGroupSize`\[1]
- `depth` **must** be less than or equal to `VkPhysicalDeviceLimits`::`maxComputeWorkGroupCount`\[2] × `VkPhysicalDeviceLimits`::`maxComputeWorkGroupSize`\[2]
- `width` × `height` × `depth` **must** be less than or equal to `VkPhysicalDeviceRayTracingPipelinePropertiesKHR`::`maxRayDispatchInvocationCount`

## See Also

[VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html)
