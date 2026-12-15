[**VkRenderingEndInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingEndInfoKHR.html) — Structure specifying render pass end information

The `VkRenderingEndInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance10
typedef struct VkRenderingEndInfoKHR {
    VkStructureType sType;
    const void* pNext;
} VkRenderingEndInfoKHR;
```

```c
// Provided by VK_EXT_fragment_density_map_offset
// Equivalent to VkRenderingEndInfoKHR
typedef VkRenderingEndInfoKHR VkRenderingEndInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## See Also

[VK\_EXT\_fragment\_density\_map\_offset](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map_offset.html), [VK\_KHR\_maintenance10](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdEndRendering2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering2KHR.html), [vkCmdEndRendering2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering2KHR.html)
