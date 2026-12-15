[**VkReleaseCapturedPipelineDataInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkReleaseCapturedPipelineDataInfoKHR.html) — Structure specifying a pipeline whose captured data is to be released

The `VkReleaseCapturedPipelineDataInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_pipeline_binary
typedef struct VkReleaseCapturedPipelineDataInfoKHR {
    VkStructureType sType;
    void* pNext;
    VkPipeline pipeline;
} VkReleaseCapturedPipelineDataInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pipeline` is the handle of the pipeline object to release the data from.

### Valid Usage

- `pipeline` **must** have been created with [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_DATA\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)
- `pipeline` **must** not have been used in a previous call to `vkReleaseCapturedPipelineDataKHR`

### Host Synchronization

- Host access to `pipeline` **must** be externally synchronized

## See Also

[VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkReleaseCapturedPipelineDataKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseCapturedPipelineDataKHR.html)
