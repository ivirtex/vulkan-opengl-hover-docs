[**vkGetAccelerationStructureMemoryRequirementsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureMemoryRequirementsNV.html) — Get acceleration structure memory requirements

An acceleration structure has memory requirements for the structure object itself, scratch space for the build, and scratch space for the update.

Scratch space is allocated as a `VkBuffer`, so for [VK\_ACCELERATION\_STRUCTURE\_MEMORY\_REQUIREMENTS\_TYPE\_BUILD\_SCRATCH\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsTypeNV.html) and [VK\_ACCELERATION\_STRUCTURE\_MEMORY\_REQUIREMENTS\_TYPE\_UPDATE\_SCRATCH\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsTypeNV.html) the `pMemoryRequirements->alignment` and `pMemoryRequirements->memoryTypeBits` values returned by this call **must** be filled with zero, and **should** be ignored by the application.

To query the memory requirements, call:

```c
// Provided by VK_NV_ray_tracing
void vkGetAccelerationStructureMemoryRequirementsNV(
    VkDevice device,
    const VkAccelerationStructureMemoryRequirementsInfoNV* pInfo,
    VkMemoryRequirements2* pMemoryRequirements);
```

## Parameters

- `device` is the logical device on which the acceleration structure was created.
- `pInfo` is a pointer to a [VkAccelerationStructureMemoryRequirementsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsInfoNV.html) structure specifying the acceleration structure to get memory requirements for.
- `pMemoryRequirements` is a pointer to a [VkMemoryRequirements2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2KHR.html) structure in which the requested acceleration structure memory requirements are returned.

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureMemoryRequirementsInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsInfoNV.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2.html)
