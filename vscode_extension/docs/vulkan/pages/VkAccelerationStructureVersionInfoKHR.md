[**VkAccelerationStructureVersionInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureVersionInfoKHR.html) — Acceleration structure version information

The `VkAccelerationStructureVersionInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkAccelerationStructureVersionInfoKHR {
    VkStructureType sType;
    const void* pNext;
    const uint8_t* pVersionData;
} VkAccelerationStructureVersionInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pVersionData` is a pointer to the version header of an acceleration structure as defined in [vkCmdCopyAccelerationStructureToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureToMemoryKHR.html).

## Description

> `pVersionData` is a *pointer* to an array of 2×[VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) `uint8_t` values instead of two [VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) arrays as the expected use case for this member is to be pointed at the header of a previously serialized acceleration structure (via [vkCmdCopyAccelerationStructureToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureToMemoryKHR.html) or [vkCopyAccelerationStructureToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyAccelerationStructureToMemoryKHR.html)) that is loaded in memory. Using arrays would necessitate extra memory copies of the UUIDs.

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDeviceAccelerationStructureCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceAccelerationStructureCompatibilityKHR.html)
