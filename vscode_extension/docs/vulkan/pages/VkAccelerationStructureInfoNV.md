[**VkAccelerationStructureInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInfoNV.html) — Structure specifying the parameters of acceleration structure object

The `VkAccelerationStructureInfoNV` structure is defined as:

```c
// Provided by VK_NV_ray_tracing
typedef struct VkAccelerationStructureInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkAccelerationStructureTypeNV type;
    VkBuildAccelerationStructureFlagsKHR flags;
    uint32_t instanceCount;
    uint32_t geometryCount;
    const VkGeometryNV* pGeometries;
} VkAccelerationStructureInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `type` is a [VkAccelerationStructureTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) value specifying the type of acceleration structure that will be created.
- `flags` is a bitmask of [VkBuildAccelerationStructureFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagBitsNV.html) specifying additional parameters of the acceleration structure.
- `instanceCount` specifies the number of instances that will be in the new acceleration structure.
- `geometryCount` specifies the number of geometries that will be in the new acceleration structure.
- `pGeometries` is a pointer to an array of `geometryCount` [VkGeometryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryNV.html) structures containing the scene data being passed into the acceleration structure.

## Description

`VkAccelerationStructureInfoNV` contains information that is used both for acceleration structure creation with [vkCreateAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructureNV.html) and in combination with the actual geometric data to build the acceleration structure with [vkCmdBuildAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructureNV.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInfoNV.html#_description)

## See Also

[VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoNV.html), [VkAccelerationStructureTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html), [VkBuildAccelerationStructureFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureFlagsKHR.html), [VkGeometryNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBuildAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructureNV.html)
