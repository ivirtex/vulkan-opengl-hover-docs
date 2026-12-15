[**vkGetDeviceInternalHandleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceInternalHandleNV.html) — Get an internal handle for a device

To obtain an internal handle for a logical device, call:

```c
// Provided by VK_NV_internal_handle
void vkGetDeviceInternalHandleNV(
    VkDevice device,
    VkInternalHandleNV* pHandle);
```

## Parameters

- `device` is the logical device to query.
- `pHandle` is a pointer to a [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html) value in which the internal handle is returned.

## See Also

[VK\_NV\_internal\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_internal_handle.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html)
