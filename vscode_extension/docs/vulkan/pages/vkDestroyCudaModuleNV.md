[**vkDestroyCudaModuleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCudaModuleNV.html) — Destroy a CUDA module

To destroy a CUDA shader module, call:

```c
// Provided by VK_NV_cuda_kernel_launch
void vkDestroyCudaModuleNV(
    VkDevice device,
    VkCudaModuleNV module,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the shader module.
- `module` is the handle of the CUDA module to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

## See Also

[VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleNV.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
