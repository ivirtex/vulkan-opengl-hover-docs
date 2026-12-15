[**vkBindDataGraphPipelineSessionMemoryARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindDataGraphPipelineSessionMemoryARM.html) — Bind device memory to a data graph pipeline session object

To attach memory to a data graph pipeline session object, call:

```c
// Provided by VK_ARM_data_graph
VkResult vkBindDataGraphPipelineSessionMemoryARM(
    VkDevice device,
    uint32_t bindInfoCount,
    const VkBindDataGraphPipelineSessionMemoryInfoARM* pBindInfos);
```

## Parameters

- `device` is the logical device that owns the data graph pipeline session and memory.
- `bindInfoCount` is the length of the `pBindInfos` array.
- `pBindInfos` is a pointer to an array of [VkBindDataGraphPipelineSessionMemoryInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDataGraphPipelineSessionMemoryInfoARM.html) structures describing graph pipeline sessions and memory to bind.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkBindDataGraphPipelineSessionMemoryInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDataGraphPipelineSessionMemoryInfoARM.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
