[**VkPipelineBinaryDataKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryDataKHR.html) — Structure specifying data and length of a pipeline binary

The `VkPipelineBinaryDataKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_binary
typedef struct VkPipelineBinaryDataKHR {
    size_t dataSize;
    void* pData;
} VkPipelineBinaryDataKHR;
```

## Members

- `dataSize` is the size of the `pData` buffer in bytes.
- `pData` is a pointer to a buffer of `dataSize` bytes that contains pipeline binary data obtained from `vkGetPipelineBinaryDataKHR`.

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkPipelineBinaryKeysAndDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeysAndDataKHR.html)
