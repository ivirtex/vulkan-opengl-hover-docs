[**VkCudaModuleCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleCreateInfoNV.html) — Structure specifying the parameters to create a CUDA Module

The `VkCudaModuleCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_cuda_kernel_launch
typedef struct VkCudaModuleCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    size_t dataSize;
    const void* pData;
} VkCudaModuleCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` **may** be `NULL` or **may** be a pointer to a structure extending this structure.
- `dataSize` is the length of the `pData` array.
- `pData` is a pointer to CUDA code.

### Valid Usage

- `dataSize` **must** be the total size in bytes of the PTX files or binary cache passed to `pData`

## See Also

[VK\_NV\_cuda\_kernel\_launch](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cuda_kernel_launch.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCudaModuleNV.html)
