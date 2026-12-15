[**VkVertexInputRate**](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputRate.html) — Specify rate at which vertex attributes are pulled from buffers

Possible values of [VkVertexInputBindingDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDescription.html)::`inputRate`, specifying the rate at which vertex attributes are pulled from buffers, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkVertexInputRate {
    VK_VERTEX_INPUT_RATE_VERTEX = 0,
    VK_VERTEX_INPUT_RATE_INSTANCE = 1,
} VkVertexInputRate;
```

## Description

- [VK\_VERTEX\_INPUT\_RATE\_VERTEX](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputRate.html) specifies that vertex attribute addressing is a function of the vertex index.
- [VK\_VERTEX\_INPUT\_RATE\_INSTANCE](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputRate.html) specifies that vertex attribute addressing is a function of the instance index.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkVertexInputBindingDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDescription.html), [VkVertexInputBindingDescription2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDescription2EXT.html)
