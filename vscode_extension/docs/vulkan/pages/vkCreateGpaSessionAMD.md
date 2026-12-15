[**vkCreateGpaSessionAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateGpaSessionAMD.html) — Create a new GPA session object

To create a GPA session object, call:

```c
// Provided by VK_AMD_gpa_interface
VkResult vkCreateGpaSessionAMD(
    VkDevice device,
    const VkGpaSessionCreateInfoAMD* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkGpaSessionAMD* pGpaSession);
```

## Parameters

- `device` is the logical device that creates the GPA session object.
- `pCreateInfo` is a pointer to a [VkGpaSessionCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionCreateInfoAMD.html) structure containing information about how the GPA session object is to be created.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pGpaSession` is a pointer to a handle in which the resulting GPA session object is returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html), [VkGpaSessionCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionCreateInfoAMD.html)
