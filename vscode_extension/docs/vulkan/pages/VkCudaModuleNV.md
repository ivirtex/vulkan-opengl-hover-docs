[**VkCudaModuleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleNV.html) — Opaque handle to a CUDA module object

CUDA modules **must** contain some kernel code and **must** expose at least one function entry point.

CUDA modules are represented by `VkCudaModuleNV` handles:

```c
// Provided by VK_NV_cuda_kernel_launch
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkCudaModuleNV)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkCudaFunctionCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionCreateInfoNV.html), [vkCreateCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaModuleNV.html), [vkDestroyCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCudaModuleNV.html), [vkGetCudaModuleCacheNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCudaModuleCacheNV.html)
