[**VkPipelineVertexInputDivisorStateCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputDivisorStateCreateInfo.html) — Structure specifying vertex attributes assignment during instanced rendering

If the [`vertexAttributeInstanceRateDivisor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-vertexAttributeInstanceRateDivisor) feature is enabled and the `pNext` chain of [VkPipelineVertexInputStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputStateCreateInfo.html) includes a `VkPipelineVertexInputDivisorStateCreateInfo` structure, then that structure controls how vertex attributes are assigned to an instance when instanced rendering is enabled.

The `VkPipelineVertexInputDivisorStateCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPipelineVertexInputDivisorStateCreateInfo {
    VkStructureType sType;
    const void* pNext;
    uint32_t vertexBindingDivisorCount;
    const VkVertexInputBindingDivisorDescription* pVertexBindingDivisors;
} VkPipelineVertexInputDivisorStateCreateInfo;
```

```c
// Provided by VK_KHR_vertex_attribute_divisor
// Equivalent to VkPipelineVertexInputDivisorStateCreateInfo
typedef VkPipelineVertexInputDivisorStateCreateInfo VkPipelineVertexInputDivisorStateCreateInfoKHR;
```

```c
// Provided by VK_EXT_vertex_attribute_divisor
// Equivalent to VkPipelineVertexInputDivisorStateCreateInfo
typedef VkPipelineVertexInputDivisorStateCreateInfo VkPipelineVertexInputDivisorStateCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `vertexBindingDivisorCount` is the number of elements in the `pVertexBindingDivisors` array.
- `pVertexBindingDivisors` is a pointer to an array of [VkVertexInputBindingDivisorDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDivisorDescription.html) structures specifying the divisor value for each binding.

## See Also

[VK\_EXT\_vertex\_attribute\_divisor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_vertex_attribute_divisor.html), [VK\_KHR\_vertex\_attribute\_divisor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_vertex_attribute_divisor.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkVertexInputBindingDivisorDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDivisorDescription.html)
