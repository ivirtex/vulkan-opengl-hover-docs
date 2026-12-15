[**vkGetImageViewHandle64NVX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageViewHandle64NVX.html) — Get the 64-bit handle for an image view for a specific descriptor type

To get the 64-bit handle for an image view, call:

```c
// Provided by VK_NVX_image_view_handle
uint64_t vkGetImageViewHandle64NVX(
    VkDevice device,
    const VkImageViewHandleInfoNVX* pInfo);
```

## Parameters

- `device` is the logical device that owns the image view.
- `pInfo` describes the image view to query and type of handle.

## See Also

[VK\_NVX\_image\_view\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_image_view_handle.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImageViewHandleInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewHandleInfoNVX.html)
