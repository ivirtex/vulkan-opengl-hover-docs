[**vkGetBufferOpaqueCaptureAddress**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferOpaqueCaptureAddress.html) — Query an opaque capture address of a buffer

To query a 64-bit buffer opaque capture address, call:

```c
// Provided by VK_VERSION_1_2
uint64_t vkGetBufferOpaqueCaptureAddress(
    VkDevice device,
    const VkBufferDeviceAddressInfo* pInfo);
```

```c
// Provided by VK_KHR_buffer_device_address
// Equivalent to vkGetBufferOpaqueCaptureAddress
uint64_t vkGetBufferOpaqueCaptureAddressKHR(
    VkDevice device,
    const VkBufferDeviceAddressInfo* pInfo);
```

## Parameters

- `device` is the logical device that the buffer was created on.
- `pInfo` is a pointer to a [VkBufferDeviceAddressInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressInfo.html) structure specifying the buffer to retrieve an address for.

## Description

The 64-bit return value is an opaque capture address of the start of `pInfo->buffer`.

If the buffer was created with a non-zero value of [VkBufferOpaqueCaptureAddressCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferOpaqueCaptureAddressCreateInfo.html)::`opaqueCaptureAddress` the return value **must** be the same address.

### Valid Usage

- The [`bufferDeviceAddress`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddress) and [`bufferDeviceAddressCaptureReplay`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressCaptureReplay) features **must** be enabled
- `pInfo->buffer` **must** have been created with the [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html) flag
- If `device` was created with multiple physical devices, then the [`bufferDeviceAddressMultiDevice`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddressMultiDevice) feature **must** be enabled

## See Also

[VK\_KHR\_buffer\_device\_address](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_buffer_device_address.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkBufferDeviceAddressInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressInfo.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
