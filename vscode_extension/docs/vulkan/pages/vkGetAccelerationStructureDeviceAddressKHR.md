[**vkGetAccelerationStructureDeviceAddressKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAccelerationStructureDeviceAddressKHR.html) — Query an address of an acceleration structure

To query the 64-bit device address for an acceleration structure, call:

```c
// Provided by VK_KHR_acceleration_structure
VkDeviceAddress vkGetAccelerationStructureDeviceAddressKHR(
    VkDevice device,
    const VkAccelerationStructureDeviceAddressInfoKHR* pInfo);
```

## Parameters

- `device` is the logical device that the acceleration structure was created on.
- `pInfo` is a pointer to a [VkAccelerationStructureDeviceAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDeviceAddressInfoKHR.html) structure specifying the acceleration structure to retrieve an address for.

## Description

The 64-bit return value is an address of the acceleration structure, which can be used for device and shader operations that involve acceleration structures, such as ray traversal and acceleration structure building.

The value returned by this command is the *acceleration structure device address* of the acceleration structure.

If the acceleration structure was created with [vkCreateAccelerationStructure2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructure2KHR.html), the return value will be the same address as `addressRange.address`, and applications do not need to call this command to obtain its acceleration structure device address.

If the acceleration structure was created with [vkCreateAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructureKHR.html) with a non-zero value of [VkAccelerationStructureCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCreateInfoKHR.html)::`deviceAddress`, the return value will be the same address.

Otherwise, if the acceleration structure was created with a `type` of [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html), the returned address **must** be consistent with the relative offset to other acceleration structures with `type` [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html) allocated with the same [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html). That is, the difference in returned addresses between the two **must** be the same as the difference in offsets provided at acceleration structure creation.

The returned address **must** be aligned to 256 bytes.

> For acceleration structures created with [vkCreateAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAccelerationStructureKHR.html), their device address **may** be different from the buffer device address corresponding to the acceleration structure’s start offset in its storage buffer for acceleration structure types other than [VK\_ACCELERATION\_STRUCTURE\_TYPE\_GENERIC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureTypeNV.html).

### Valid Usage

- The [`VkPhysicalDeviceAccelerationStructureFeaturesKHR`::`accelerationStructure`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-accelerationStructure) feature **must** be enabled
- If `device` was created with multiple physical devices, then the [`bufferDeviceAddressMultiDevice`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressMultiDevice) feature **must** be enabled
- If the buffer on which `pInfo->accelerationStructure` was placed is non-sparse then it **must** be bound completely and contiguously to a single `VkDeviceMemory` object
- The buffer on which `pInfo->accelerationStructure` was placed **must** have been created with the [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [VkAccelerationStructureDeviceAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureDeviceAddressInfoKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
