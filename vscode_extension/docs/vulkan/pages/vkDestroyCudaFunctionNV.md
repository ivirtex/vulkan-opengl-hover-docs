[**vkDestroyCudaFunctionNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCudaFunctionNV.html) — Destroy a CUDA function

To destroy a CUDA function handle, call:

```c
// Provided by VK_NV_cuda_kernel_launch
void vkDestroyCudaFunctionNV(
    VkDevice device,
    VkCudaFunctionNV function,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the Function.
- `function` is the handle of the CUDA function to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

## See Also

[VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionNV.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
