[**VkBufferView**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html) — Opaque handle to a buffer view object

A *buffer view* represents a contiguous range of a buffer and a specific format to be used to interpret the data. Buffer views are used to enable shaders to access buffer contents using [image operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures). In order to create a valid buffer view, the buffer **must** have been created with at least one of the following usage flags:

- [VK\_BUFFER\_USAGE\_UNIFORM\_TEXEL\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
- [VK\_BUFFER\_USAGE\_STORAGE\_TEXEL\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)

Buffer views are represented by `VkBufferView` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkBufferView)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkExportMetalTextureInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalTextureInfoEXT.html), [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html), [vkCreateBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateBufferView.html), [vkDestroyBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyBufferView.html)
