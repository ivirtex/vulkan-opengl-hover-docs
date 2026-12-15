[**VkCudaFunctionNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionNV.html) — Opaque handle to a CUDA function object

CUDA functions are represented by `VkCudaFunctionNV` handles. Handles to `global` functions **may** then be used to issue a kernel launch (i.e. dispatch) from a commandbuffer. See [Dispatching Command for CUDA PTX kernel](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#cudadispatch).

```c
// Provided by VK_NV_cuda_kernel_launch
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkCudaFunctionNV)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkCudaLaunchInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaLaunchInfoNV.html), [vkCreateCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaFunctionNV.html), [vkDestroyCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyCudaFunctionNV.html)
