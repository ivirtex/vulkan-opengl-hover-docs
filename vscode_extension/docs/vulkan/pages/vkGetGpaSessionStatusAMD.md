[**vkGetGpaSessionStatusAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetGpaSessionStatusAMD.html) — Getting the status of a GPA session

Once a GPA session has ended, its status can be queried by:

```c
// Provided by VK_AMD_gpa_interface
VkResult vkGetGpaSessionStatusAMD(
    VkDevice device,
    VkGpaSessionAMD gpaSession);
```

## Parameters

- `device` is the logical device used to create the GPA session.
- `gpaSession` is the session whose status is queried.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html)
