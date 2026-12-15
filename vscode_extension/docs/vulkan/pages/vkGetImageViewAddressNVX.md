[**vkGetImageViewAddressNVX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageViewAddressNVX.html) — Get the device address of an image view

To get the device address for an image view, call:

```c
// Provided by VK_NVX_image_view_handle
VkResult vkGetImageViewAddressNVX(
    VkDevice device,
    VkImageView imageView,
    VkImageViewAddressPropertiesNVX* pProperties);
```

## Parameters

- `device` is the logical device that owns the image view.
- `imageView` is a handle to the image view.
- `pProperties` contains the device address and size when the call returns.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NVX\_image\_view\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_image_view_handle.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkImageViewAddressPropertiesNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewAddressPropertiesNVX.html)
