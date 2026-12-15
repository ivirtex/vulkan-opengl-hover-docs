[**VkCuLaunchInfoNVX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuLaunchInfoNVX.html) — Stub description of VkCuLaunchInfoNVX

There is currently no specification language written for this type. This section acts only as placeholder and to avoid dead links in the Specification and reference pages.

```c
// Provided by VK_NVX_binary_import
typedef struct VkCuLaunchInfoNVX {
    VkStructureType sType;
    const void* pNext;
    VkCuFunctionNVX function;
    uint32_t gridDimX;
    uint32_t gridDimY;
    uint32_t gridDimZ;
    uint32_t blockDimX;
    uint32_t blockDimY;
    uint32_t blockDimZ;
    uint32_t sharedMemBytes;
    size_t paramCount;
    const void* const * pParams;
    size_t extraCount;
    const void* const * pExtras;
} VkCuLaunchInfoNVX;
```

## See Also

[VK\_NVX\_binary\_import](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_binary_import.html), [VkCuFunctionNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuFunctionNVX.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCuLaunchKernelNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCuLaunchKernelNVX.html)
