[**VkPipelineBinaryKeyKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeyKHR.html) — Structure specifying a key to a pipeline binary

The `VkPipelineBinaryKeyKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_binary
typedef struct VkPipelineBinaryKeyKHR {
    VkStructureType sType;
    void* pNext;
    uint32_t keySize;
    uint8_t key[VK_MAX_PIPELINE_BINARY_KEY_SIZE_KHR];
} VkPipelineBinaryKeyKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `keySize` is the size, in bytes, of valid data returned in `key`.
- `key` is a buffer of opaque data specifying a pipeline binary key.

## Description

Any returned values beyond the first `keySize` bytes are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison). Implementations **must** return a `keySize` greater than 0, and less-or-equal to [VK\_MAX\_PIPELINE\_BINARY\_KEY\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_PIPELINE_BINARY_KEY_SIZE_KHR.html).

Two keys are considered equal if `keySize` is equal and the first `keySize` bytes of `key` compare equal.

Implementations **may** return a different `keySize` for different binaries.

Implementations **should** ensure that `keySize` is large enough to uniquely identify a pipeline binary.

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkPipelineBinaryKeysAndDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeysAndDataKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetPipelineBinaryDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineBinaryDataKHR.html), [vkGetPipelineKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineKeyKHR.html)
