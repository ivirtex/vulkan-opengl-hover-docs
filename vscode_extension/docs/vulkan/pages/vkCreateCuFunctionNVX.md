[**vkCreateCuFunctionNVX**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCuFunctionNVX.html) — Stub description of vkCreateCuFunctionNVX

There is currently no specification language written for this command. This section acts only as placeholder and to avoid dead links in the Specification and reference pages.

```c
// Provided by VK_NVX_binary_import
VkResult vkCreateCuFunctionNVX(
    VkDevice device,
    const VkCuFunctionCreateInfoNVX* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkCuFunctionNVX* pFunction);
```

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NVX\_binary\_import](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_binary_import.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkCuFunctionCreateInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuFunctionCreateInfoNVX.html), [VkCuFunctionNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuFunctionNVX.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
