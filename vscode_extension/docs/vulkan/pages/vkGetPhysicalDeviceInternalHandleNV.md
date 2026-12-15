[**vkGetPhysicalDeviceInternalHandleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceInternalHandleNV.html) — Get an internal handle for a physical device

To obtain an internal handle for a physical device, call:

```c
// Provided by VK_NV_internal_handle
void vkGetPhysicalDeviceInternalHandleNV(
    VkPhysicalDevice physicalDevice,
    VkInternalHandleNV* pHandle);
```

## Parameters

- `physicalDevice` is the physical device to query.
- `pHandle` is a pointer to a [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html) value in which the internal handle is returned.

## See Also

[VK\_NV\_internal\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_internal_handle.html), [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
