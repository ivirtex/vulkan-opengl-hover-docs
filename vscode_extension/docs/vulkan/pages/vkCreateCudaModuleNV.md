[**vkCreateCudaModuleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaModuleNV.html) — Creates a new CUDA module object

To create a CUDA module, call:

```c
// Provided by VK_NV_cuda_kernel_launch
VkResult vkCreateCudaModuleNV(
    VkDevice device,
    const VkCudaModuleCreateInfoNV* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkCudaModuleNV* pModule);
```

## Parameters

- `device` is the logical device that creates the shader module.
- `pCreateInfo` is a pointer to a [VkCudaModuleCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleCreateInfoNV.html) structure.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pModule` is a pointer to a [VkCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleNV.html) handle in which the resulting CUDA module object is returned.

## Description

Once a CUDA module has been created, the application **may** create the function entry point, which **must** refer to one function in the module.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkCudaModuleCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleCreateInfoNV.html), [VkCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleNV.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
