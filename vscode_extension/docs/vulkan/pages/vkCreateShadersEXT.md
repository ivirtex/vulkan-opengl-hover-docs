[**vkCreateShadersEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShadersEXT.html) — Create one or more new shaders

To create one or more shader objects, call:

```c
// Provided by VK_EXT_shader_object
VkResult vkCreateShadersEXT(
    VkDevice device,
    uint32_t createInfoCount,
    const VkShaderCreateInfoEXT* pCreateInfos,
    const VkAllocationCallbacks* pAllocator,
    VkShaderEXT* pShaders);
```

## Parameters

- `device` is the logical device that creates the shader objects.
- `createInfoCount` is the length of the `pCreateInfos` and `pShaders` arrays.
- `pCreateInfos` is a pointer to an array of [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html) structures.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pShaders` is a pointer to an array of [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html) handles in which the resulting shader objects are returned.

## Description

When this function returns, whether or not it succeeds, it is guaranteed that every element of `pShaders` will have been overwritten by either [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or a valid `VkShaderEXT` handle.

This means that whenever shader creation fails, the application **can** determine which shader the returned error pertains to by locating the first [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) element in `pShaders`. It also means that an application **can** reliably clean up from a failed call by iterating over the `pShaders` array and destroying every element that is not [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShadersEXT.html#_description)

### Return Codes

On success, this command returns

`VK_INCOMPATIBLE_SHADER_BINARY_EXT`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html), [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html)
