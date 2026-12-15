[**VkCopyMemoryToAccelerationStructureInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToAccelerationStructureInfoKHR.html) — Parameters for deserializing an acceleration structure

The `VkCopyMemoryToAccelerationStructureInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_acceleration_structure
typedef struct VkCopyMemoryToAccelerationStructureInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkDeviceOrHostAddressConstKHR src;
    VkAccelerationStructureKHR dst;
    VkCopyAccelerationStructureModeKHR mode;
} VkCopyMemoryToAccelerationStructureInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `src` is the device or host address of memory containing the source data for the copy.
- `dst` is the target acceleration structure for the copy.
- `mode` is a [VkCopyAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeKHR.html) value specifying additional operations to perform during the copy.

## Description

If the serialized data in `src` represents a top-level acceleration structure, `dst` **must** have been created with a value of [VkAccelerationStructureCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html)::`type` equal to either [VK\_ACCELERATION\_STRUCTURE\_TYPE\_TOP\_LEVEL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) or [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html).

If the serialized data in `src` represents a mid-level acceleration structure, `dst` **must** have been created with a value of [VkAccelerationStructureCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html)::`type` equal to either [VK\_ACCELERATION\_STRUCTURE\_TYPE\_MID\_LEVEL\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) or [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html).

If the serialized data in `src` represents a bottom-level acceleration structure, `dst` **must** have been created with a value of [VkAccelerationStructureCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html)::`type` equal to either [VK\_ACCELERATION\_STRUCTURE\_TYPE\_BOTTOM\_LEVEL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) or [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToAccelerationStructureInfoKHR.html#_description)

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html), [VkCopyAccelerationStructureModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyAccelerationStructureModeKHR.html), [VkDeviceOrHostAddressConstKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyMemoryToAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToAccelerationStructureKHR.html), [vkCopyMemoryToAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToAccelerationStructureKHR.html)
