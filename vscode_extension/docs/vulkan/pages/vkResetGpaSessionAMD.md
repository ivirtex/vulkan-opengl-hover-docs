[**vkResetGpaSessionAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetGpaSessionAMD.html) — Reset a GPA session

To reset a GPA session for reuse, call:

```c
// Provided by VK_AMD_gpa_interface
VkResult vkResetGpaSessionAMD(
    VkDevice device,
    VkGpaSessionAMD gpaSession);
```

## Parameters

- `device` is the logical device the GPA session was created from.
- `gpaSession` is the handle of the GPA session to reset.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html)
