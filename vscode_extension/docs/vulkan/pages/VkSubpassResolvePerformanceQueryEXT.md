[**VkSubpassResolvePerformanceQueryEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassResolvePerformanceQueryEXT.html) — Structure specifying the efficiency of subpass resolve for an attachment with a format

To query the performance characteristics of a [subpass resolve](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-subpass) operation for an attachment with a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), add a [VkSubpassResolvePerformanceQueryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassResolvePerformanceQueryEXT.html) structure to the `pNext` chain of [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html).

The [VkSubpassResolvePerformanceQueryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassResolvePerformanceQueryEXT.html) structure is defined as:

```c
// Provided by VK_EXT_multisampled_render_to_single_sampled
typedef struct VkSubpassResolvePerformanceQueryEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 optimal;
} VkSubpassResolvePerformanceQueryEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `optimal` specifies that a subpass resolve operation is optimally performed.

## Description

If `optimal` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) for a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), using a subpass resolve operation on a multisampled attachment with this format can incur additional costs, including additional memory bandwidth usage and a higher memory footprint. If an attachment with such a format is used in a [multisampled-render-to-single-sampled](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#subpass-multisampledrendertosinglesampled) subpass, the additional memory and memory bandwidth usage can nullify the benefits of using the `VK_EXT_multisampled_render_to_single_sampled` extension.

## See Also

[VK\_EXT\_multisampled\_render\_to\_single\_sampled](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_multisampled_render_to_single_sampled.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
