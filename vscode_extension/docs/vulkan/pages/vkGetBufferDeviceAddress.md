[**vkGetBufferDeviceAddress**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html) — Query an address of a buffer

To query a 64-bit buffer device address value which can be used to identify a buffer to API commands or through which buffer memory **can** be accessed, call:

```c
// Provided by VK_VERSION_1_2
VkDeviceAddress vkGetBufferDeviceAddress(
    VkDevice device,
    const VkBufferDeviceAddressInfo* pInfo);
```

```c
// Provided by VK_KHR_buffer_device_address
// Equivalent to vkGetBufferDeviceAddress
VkDeviceAddress vkGetBufferDeviceAddressKHR(
    VkDevice device,
    const VkBufferDeviceAddressInfo* pInfo);
```

```c
// Provided by VK_EXT_buffer_device_address
// Equivalent to vkGetBufferDeviceAddress
VkDeviceAddress vkGetBufferDeviceAddressEXT(
    VkDevice device,
    const VkBufferDeviceAddressInfo* pInfo);
```

## Parameters

- `device` is the logical device that the buffer was created on.
- `pInfo` is a pointer to a [VkBufferDeviceAddressInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressInfo.html) structure specifying the buffer to retrieve an address for.

## Description

The 64-bit return value, `bufferBaseAddress`, is an address of the start of `pInfo->buffer`. Addresses in the range \[`bufferBaseAddress`, `bufferBaseAddress` + [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html)::`size`) **can** be used to access the memory bound to this buffer on the device.

A value of zero is reserved as a “null” pointer and **must** not be returned as a valid buffer device address.

If the buffer was created with a non-zero value of [VkBufferOpaqueCaptureAddressCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferOpaqueCaptureAddressCreateInfo.html)::`opaqueCaptureAddress` or [VkBufferDeviceAddressCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressCreateInfoEXT.html)::`deviceAddress`, the return value will be the same address that was returned at capture time.

The returned address **must** satisfy alignment requirements if certain conditions are met, outlined below. The required alignment **must** be observed for either the returned address of the buffer, or, if the buffer was created without [VK\_BUFFER\_CREATE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html), the returned address of the buffer minus [VkBindBufferMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfo.html)::`memoryOffset` or equivalent [vkBindBufferMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindBufferMemory.html) offset. The required alignment is the maximum of the following values:

- The value of [VkMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements.html)::`alignment` queried via [vkGetBufferMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferMemoryRequirements.html) for `pInfo->buffer`
- [`minStorageBufferOffsetAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-minStorageBufferOffsetAlignment) if `pInfo->buffer` was created with [VK\_BUFFER\_USAGE\_2\_STORAGE\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- [`minUniformBufferOffsetAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-minUniformBufferOffsetAlignment) if `pInfo->buffer` was created with [VK\_BUFFER\_USAGE\_2\_UNIFORM\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- [`minTexelBufferOffsetAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-minTexelBufferOffsetAlignment) if `pInfo->buffer` was created with [VK\_BUFFER\_USAGE\_2\_STORAGE\_TEXEL\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) or [VK\_BUFFER\_USAGE\_2\_UNIFORM\_TEXEL\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- [`resourceHeapAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-resourceHeapAlignment) if `pInfo->buffer` was created with [VK\_BUFFER\_USAGE\_2\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- [`samplerHeapAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-samplerHeapAlignment) if `pInfo->buffer` was created with [VK\_BUFFER\_USAGE\_2\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- [`descriptorBufferOffsetAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-descriptorBufferOffsetAlignment) if `pInfo->buffer` was created with [VK\_BUFFER\_USAGE\_2\_SAMPLER\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) or [VK\_BUFFER\_USAGE\_2\_RESOURCE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- [VkBufferDeviceAddressAlignmentAllocateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html)::`alignment` if `pInfo->buffer` was created without [VK\_BUFFER\_CREATE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) and the bound [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) was created with specified non-zero alignment of [VkBufferDeviceAddressAlignmentAllocateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html)::`alignment`
- [VkBufferDeviceAddressAlignmentAllocateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html)::`alignment` if `pInfo->buffer` was created with [VK\_BUFFER\_CREATE\_SPARSE\_BINDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html), and the buffer was created with non-zero [VkBufferDeviceAddressAlignmentAllocateInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressAlignmentAllocateInfoVALVE.html)::`alignment`
- 256, if `pInfo->buffer` was created with [VK\_BUFFER\_USAGE\_2\_ACCELERATION\_STRUCTURE\_STORAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html), and `VK_KHR_device_address_commands` is supported

If multiple [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) objects are bound to overlapping ranges of [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), implementations **may** return address ranges which overlap. In this case, it is ambiguous which [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) is associated with any given device address. For purposes of valid usage, if multiple [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) objects **can** be attributed to a device address, a [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) is selected such that valid usage passes, if it exists.

### Valid Usage

- The [`bufferDeviceAddress`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddress) feature or the [VkPhysicalDeviceBufferDeviceAddressFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBufferDeviceAddressFeaturesEXT.html)::`bufferDeviceAddress` feature **must** be enabled, and at least one of the following conditions **must** be met

  - `buffer` is sparse
  - `buffer` is bound completely and contiguously to a single `VkDeviceMemory` object
  - `buffer` was created with the [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) flag and the [VkPhysicalDeviceBufferDeviceAddressFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBufferDeviceAddressFeaturesEXT.html)::`bufferDeviceAddress` feature is enabled on the device
- If `device` was created with multiple physical devices, then the [`bufferDeviceAddressMultiDevice`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressMultiDevice) or [VkPhysicalDeviceBufferDeviceAddressFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBufferDeviceAddressFeaturesEXT.html)::`bufferDeviceAddressMultiDevice` feature **must** be enabled

## See Also

[VK\_EXT\_buffer\_device\_address](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_buffer_device_address.html), [VK\_KHR\_buffer\_device\_address](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_buffer_device_address.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkBufferDeviceAddressInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressInfo.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
