[**vkCreateCudaFunctionNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaFunctionNV.html) — Creates a new CUDA function object

To create a CUDA function, call:

```c
// Provided by VK_NV_cuda_kernel_launch
VkResult vkCreateCudaFunctionNV(
    VkDevice device,
    const VkCudaFunctionCreateInfoNV* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkCudaFunctionNV* pFunction);
```

## Parameters

- `device` is the logical device that creates the shader module.
- `pCreateInfo` is a pointer to a [VkCudaFunctionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionCreateInfoNV.html) structure.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pFunction` is a pointer to a [VkCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionNV.html) handle in which the resulting CUDA function object is returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkCudaFunctionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionCreateInfoNV.html), [VkCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionNV.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
