[**VkVertexInputBindingDescription**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDescription.html) — Structure specifying vertex input binding description

Each vertex input binding is specified by the `VkVertexInputBindingDescription` structure, defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkVertexInputBindingDescription {
    uint32_t binding;
    uint32_t stride;
    VkVertexInputRate inputRate;
} VkVertexInputBindingDescription;
```

## Members

- `binding` is the binding number that this structure describes.
- `stride` is the byte stride between consecutive elements within the buffer.
- `inputRate` is a [VkVertexInputRate](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputRate.html) value specifying whether vertex attribute addressing is a function of the vertex index or of the instance index.

### Valid Usage

- `binding` **must** be less than `VkPhysicalDeviceLimits`::`maxVertexInputBindings`
- `stride` **must** be less than or equal to `VkPhysicalDeviceLimits`::`maxVertexInputBindingStride`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPipelineVertexInputStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputStateCreateInfo.html), [VkVertexInputRate](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputRate.html)
