[**vkBindOpticalFlowSessionImageNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindOpticalFlowSessionImageNV.html) — Bind image to an optical flow session

To bind a Vulkan image to an optical flow session object, call:

```c
// Provided by VK_NV_optical_flow
VkResult vkBindOpticalFlowSessionImageNV(
    VkDevice device,
    VkOpticalFlowSessionNV session,
    VkOpticalFlowSessionBindingPointNV bindingPoint,
    VkImageView view,
    VkImageLayout layout);
```

## Parameters

- `device` is the device which owns the optical flow session object `session`.
- `session` is the optical flow session object to which the image view is to be bound.
- `bindingPoint` specifies the binding point [VkOpticalFlowSessionBindingPointNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html) to which the image view is bound.
- `view` is a [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) to be bound.
- `layout` **must** specify the layout that the image subresources accessible from `view` will be in at the time the optical flow vectors are calculated with [vkCmdOpticalFlowExecuteNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdOpticalFlowExecuteNV.html) on a `VkDevice`.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_optical_flow.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkOpticalFlowSessionBindingPointNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionBindingPointNV.html), [VkOpticalFlowSessionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionNV.html)
