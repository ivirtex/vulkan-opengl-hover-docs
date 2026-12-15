[**VkPipelineBinaryKeysAndDataKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeysAndDataKHR.html) — Structure specifying arrays of key and data pairs

The `VkPipelineBinaryKeysAndDataKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_binary
typedef struct VkPipelineBinaryKeysAndDataKHR {
    uint32_t binaryCount;
    const VkPipelineBinaryKeyKHR* pPipelineBinaryKeys;
    const VkPipelineBinaryDataKHR* pPipelineBinaryData;
} VkPipelineBinaryKeysAndDataKHR;
```

## Members

- `binaryCount` is the size of the `pPipelineBinaryKeys` and `pPipelineBinaryData` arrays.
- `pPipelineBinaryKeys` is a pointer to an array of [VkPipelineBinaryKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeyKHR.html) structures containing the pipeline binary keys.
- `pPipelineBinaryData` is a pointer to an array of [VkPipelineBinaryDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryDataKHR.html) structures containing the pipeline binary data.

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkPipelineBinaryCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryCreateInfoKHR.html), [VkPipelineBinaryDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryDataKHR.html), [VkPipelineBinaryKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeyKHR.html)
