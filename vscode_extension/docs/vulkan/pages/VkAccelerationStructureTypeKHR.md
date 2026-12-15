[**VkAccelerationStructureTypeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeKHR.html) — Type of acceleration structure

Values which **can** be set in [VkAccelerationStructureCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html)::`type` or [VkAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInfoNV.html)::`type` specifying the type of acceleration structure, are:

```c
// Provided by VK_KHR_acceleration_structure
typedef enum VkAccelerationStructureTypeKHR {
    VK_ACCELERATION_STRUCTURE_TYPE_TOP_LEVEL_KHR = 0,
    VK_ACCELERATION_STRUCTURE_TYPE_BOTTOM_LEVEL_KHR = 1,
    VK_ACCELERATION_STRUCTURE_TYPE_GENERIC_KHR = 2,
  // Provided by VK_KHR_opacity_micromap
    VK_ACCELERATION_STRUCTURE_TYPE_OPACITY_MICROMAP_KHR = 1000623000,
#ifdef VK_ENABLE_BETA_EXTENSIONS
  // Provided by VK_AMDX_multi_level_acceleration_structure
    VK_ACCELERATION_STRUCTURE_TYPE_MID_LEVEL_AMDX = 1000648000,
#endif
  // Provided by VK_NV_ray_tracing
    VK_ACCELERATION_STRUCTURE_TYPE_TOP_LEVEL_NV = VK_ACCELERATION_STRUCTURE_TYPE_TOP_LEVEL_KHR,
  // Provided by VK_NV_ray_tracing
    VK_ACCELERATION_STRUCTURE_TYPE_BOTTOM_LEVEL_NV = VK_ACCELERATION_STRUCTURE_TYPE_BOTTOM_LEVEL_KHR,
} VkAccelerationStructureTypeKHR;
```

```c
// Provided by VK_NV_ray_tracing
// Equivalent to VkAccelerationStructureTypeKHR
typedef VkAccelerationStructureTypeKHR VkAccelerationStructureTypeNV;
```

## Description

- [VK\_ACCELERATION\_STRUCTURE\_TYPE\_TOP\_LEVEL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) is a top-level acceleration structure containing instance data referring to mid-level or bottom-level acceleration structures.
- [VK\_ACCELERATION\_STRUCTURE\_TYPE\_BOTTOM\_LEVEL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) is a bottom-level acceleration structure containing the AABBs or geometry to be intersected.
- [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) is an acceleration structure whose type is determined at build time used for special circumstances. In these cases, the acceleration structure type is not known at creation time, but **must** be specified at build time as micromap, top, mid-level, or bottom.
- [VK\_ACCELERATION\_STRUCTURE\_TYPE\_OPACITY\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) is a micromap containing opacity information, which **can** be referenced by geometry in bottom-level acceleration structures.
- [VK\_ACCELERATION\_STRUCTURE\_TYPE\_MID\_LEVEL\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) is a mid-level acceleration structure referring to mid-level or bottom-level acceleration structures.

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html), [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html), [VkAccelerationStructureCreateInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfo2KHR.html), [VkAccelerationStructureCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html), [VkAccelerationStructureInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInfoNV.html)
