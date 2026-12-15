[**VkAccelerationStructureMemoryRequirementsInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsInfoNV.html) — Structure specifying acceleration to query for memory requirements

The `VkAccelerationStructureMemoryRequirementsInfoNV` structure is defined as:

```c
// Provided by VK_NV_ray_tracing
typedef struct VkAccelerationStructureMemoryRequirementsInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkAccelerationStructureMemoryRequirementsTypeNV type;
    VkAccelerationStructureNV accelerationStructure;
} VkAccelerationStructureMemoryRequirementsInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `type` selects the type of memory requirement being queried. [VK\_ACCELERATION\_STRUCTURE\_MEMORY\_REQUIREMENTS\_TYPE\_OBJECT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsTypeNV.html) returns the memory requirements for the object itself. [VK\_ACCELERATION\_STRUCTURE\_MEMORY\_REQUIREMENTS\_TYPE\_BUILD\_SCRATCH\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsTypeNV.html) returns the memory requirements for the scratch memory when doing a build. [VK\_ACCELERATION\_STRUCTURE\_MEMORY\_REQUIREMENTS\_TYPE\_UPDATE\_SCRATCH\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsTypeNV.html) returns the memory requirements for the scratch memory when doing an update.
- `accelerationStructure` is the acceleration structure to be queried for memory requirements.

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureMemoryRequirementsTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureMemoryRequirementsTypeNV.html), [VkAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetAccelerationStructureMemoryRequirementsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureMemoryRequirementsNV.html)
