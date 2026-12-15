[**VkTraceRaysIndirectCommand2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTraceRaysIndirectCommand2KHR.html) — Structure specifying the parameters of an indirect trace ray command with indirect shader binding tables

The `VkTraceRaysIndirectCommand2KHR` structure is defined as:

```c
// Provided by VK_KHR_ray_tracing_maintenance1 with VK_KHR_ray_tracing_pipeline
typedef struct VkTraceRaysIndirectCommand2KHR {
    VkDeviceAddress raygenShaderRecordAddress;
    VkDeviceSize raygenShaderRecordSize;
    VkDeviceAddress missShaderBindingTableAddress;
    VkDeviceSize missShaderBindingTableSize;
    VkDeviceSize missShaderBindingTableStride;
    VkDeviceAddress hitShaderBindingTableAddress;
    VkDeviceSize hitShaderBindingTableSize;
    VkDeviceSize hitShaderBindingTableStride;
    VkDeviceAddress callableShaderBindingTableAddress;
    VkDeviceSize callableShaderBindingTableSize;
    VkDeviceSize callableShaderBindingTableStride;
    uint32_t width;
    uint32_t height;
    uint32_t depth;
} VkTraceRaysIndirectCommand2KHR;
```

## Members

- `raygenShaderRecordAddress` is a [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) of the ray generation shader binding table record used by this command.
- `raygenShaderRecordSize` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) number of bytes corresponding to the ray generation shader binding table record at base address `raygenShaderRecordAddress`.
- `missShaderBindingTableAddress` is a [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) of the first record in the miss shader binding table used by this command.
- `missShaderBindingTableSize` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) number of bytes corresponding to the total size of the miss shader binding table at `missShaderBindingTableAddress` that may be accessed by this command.
- `missShaderBindingTableStride` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) number of bytes between records of the miss shader binding table.
- `hitShaderBindingTableAddress` is a [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) of the first record in the hit shader binding table used by this command.
- `hitShaderBindingTableSize` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) number of bytes corresponding to the total size of the hit shader binding table at `hitShaderBindingTableAddress` that may be accessed by this command.
- `hitShaderBindingTableStride` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) number of bytes between records of the hit shader binding table.
- `callableShaderBindingTableAddress` is a [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html) of the first record in the callable shader binding table used by this command.
- `callableShaderBindingTableSize` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) number of bytes corresponding to the total size of the callable shader binding table at `callableShaderBindingTableAddress` that may be accessed by this command.
- `callableShaderBindingTableStride` is a [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) number of bytes between records of the callable shader binding table.
- `width` is the width of the ray trace query dimensions.
- `height` is the height of the ray trace query dimensions.
- `depth` is the depth of the ray trace query dimensions.

## Description

The members of `VkTraceRaysIndirectCommand2KHR` have the same meaning as the similarly named parameters of [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html).

Indirect shader binding table buffer parameters **must** satisfy the same memory alignment and binding requirements as their counterparts in [vkCmdTraceRaysIndirectKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysIndirectKHR.html) and [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkTraceRaysIndirectCommand2KHR.html#_description)

## See Also

[VK\_KHR\_ray\_tracing\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_maintenance1.html), [VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
