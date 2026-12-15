[**VkAccelerationStructureGeometryKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryKHR.html) — Structure specifying geometries to be built into an acceleration structure

The `VkAccelerationStructureGeometryKHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkAccelerationStructureGeometryKHR {
    VkStructureType sType;
    const void* pNext;
    VkGeometryTypeKHR geometryType;
    VkAccelerationStructureGeometryDataKHR geometry;
    VkGeometryFlagsKHR flags;
} VkAccelerationStructureGeometryKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `geometryType` describes which type of geometry this `VkAccelerationStructureGeometryKHR` refers to.
- `geometry` is a [VkAccelerationStructureGeometryDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryDataKHR.html) union describing the geometry data for the relevant geometry type.
- `flags` is a bitmask of [VkGeometryFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagBitsKHR.html) values describing additional properties of how the geometry should be built.

### Valid Usage

- If `geometryType` is [VK\_GEOMETRY\_TYPE\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html), `pNext` chain **must** include a single [VkAccelerationStructureGeometryMicromapDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryMicromapDataKHR.html) structure
- If `geometryType` is [VK\_GEOMETRY\_TYPE\_MICROMAP\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeNV.html), `flags` **must** be `0`

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html), [VkAccelerationStructureGeometryDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureGeometryDataKHR.html), [VkGeometryFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryFlagsKHR.html), [VkGeometryTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkGeometryTypeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
