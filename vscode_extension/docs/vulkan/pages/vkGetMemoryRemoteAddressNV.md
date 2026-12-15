[**vkGetMemoryRemoteAddressNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryRemoteAddressNV.html) — Get an address for a memory object accessible by remote devices

To export an address representing the payload of a Vulkan device memory object accessible by remote devices, call:

```c
// Provided by VK_NV_external_memory_rdma
VkResult vkGetMemoryRemoteAddressNV(
    VkDevice device,
    const VkMemoryGetRemoteAddressInfoNV* pMemoryGetRemoteAddressInfo,
    VkRemoteAddressNV* pAddress);
```

## Parameters

- `device` is the logical device that created the device memory being exported.
- `pMemoryGetRemoteAddressInfo` is a pointer to a [VkMemoryGetRemoteAddressInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetRemoteAddressInfoNV.html) structure containing parameters of the export operation.
- `pAddress` is a pointer to a [VkRemoteAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRemoteAddressNV.html) value in which an address representing the payload of the device memory object is returned.

## Description

More communication may be required between the kernel-mode drivers of the devices involved. This information is out of scope of this documentation and should be requested from the vendors of the devices.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INVALID_EXTERNAL_HANDLE`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_external\_memory\_rdma](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_memory_rdma.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMemoryGetRemoteAddressInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetRemoteAddressInfoNV.html), [VkRemoteAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRemoteAddressNV.html)
