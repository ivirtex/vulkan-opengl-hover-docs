[**VkCuFunctionCreateInfoNVX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuFunctionCreateInfoNVX.html) — Stub description of VkCuFunctionCreateInfoNVX

There is currently no specification language written for this type. This section acts only as placeholder and to avoid dead links in the Specification and reference pages.

```c
// Provided by VK_NVX_binary_import
typedef struct VkCuFunctionCreateInfoNVX {
    VkStructureType sType;
    const void* pNext;
    VkCuModuleNVX module;
    const char* pName;
} VkCuFunctionCreateInfoNVX;
```

## See Also

[VK\_NVX\_binary\_import](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_binary_import.html), [VkCuModuleNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuModuleNVX.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateCuFunctionNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCuFunctionNVX.html)
