[**VkBuildAccelerationStructureModeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureModeKHR.html) — Enum specifying the type of build operation to perform

The [VkBuildAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureModeKHR.html) enumeration is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef enum VkBuildAccelerationStructureModeKHR {
    VK_BUILD_ACCELERATION_STRUCTURE_MODE_BUILD_KHR = 0,
    VK_BUILD_ACCELERATION_STRUCTURE_MODE_UPDATE_KHR = 1,
} VkBuildAccelerationStructureModeKHR;
```

## Description

- [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MODE\_BUILD\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureModeKHR.html) specifies that the destination acceleration structure will be built using the specified geometries.
- [VK\_BUILD\_ACCELERATION\_STRUCTURE\_MODE\_UPDATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildAccelerationStructureModeKHR.html) specifies that the destination acceleration structure will be built using data in a source acceleration structure, updated by the specified geometries.

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkAccelerationStructureBuildGeometryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureBuildGeometryInfoKHR.html)
