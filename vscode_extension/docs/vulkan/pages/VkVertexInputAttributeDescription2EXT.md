[**VkVertexInputAttributeDescription2EXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputAttributeDescription2EXT.html) — Structure specifying the extended vertex input attribute description

The `VkVertexInputAttributeDescription2EXT` structure is defined as:

```c
// Provided by VK_EXT_shader_object, VK_EXT_vertex_input_dynamic_state
typedef struct VkVertexInputAttributeDescription2EXT {
    VkStructureType sType;
    void* pNext;
    uint32_t location;
    uint32_t binding;
    VkFormat format;
    uint32_t offset;
} VkVertexInputAttributeDescription2EXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `location` is the shader input location number for this attribute.
- `binding` is the binding number which this attribute takes its data from.
- `format` is the size and type of the vertex attribute data.
- `offset` is a byte offset of this attribute relative to the start of an element in the vertex input binding.

### Valid Usage

- `location` **must** be less than `VkPhysicalDeviceLimits`::`maxVertexInputAttributes`
- `binding` **must** be less than `VkPhysicalDeviceLimits`::`maxVertexInputBindings`
- `offset` **must** be less than or equal to `VkPhysicalDeviceLimits`::`maxVertexInputAttributeOffset`
- The [format features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-buffer-view-format-features) of `format` **must** contain [VK\_FORMAT\_FEATURE\_VERTEX\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)

## See Also

[VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VK\_EXT\_vertex\_input\_dynamic\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_vertex_input_dynamic_state.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdSetVertexInputEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetVertexInputEXT.html)
