[**VkGpaSampleBeginInfoAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleBeginInfoAMD.html) — Structure specifying parameters of a GPA sample

The `VkGpaSampleBeginInfoAMD` structure is defined as:

```c
// Provided by VK_AMD_gpa_interface
typedef struct VkGpaSampleBeginInfoAMD {
    VkStructureType sType;
    const void* pNext;
    VkGpaSampleTypeAMD sampleType;
    VkBool32 sampleInternalOperations;
    VkBool32 cacheFlushOnCounterCollection;
    VkBool32 sqShaderMaskEnable;
    VkGpaSqShaderStageFlagsAMD sqShaderMask;
    uint32_t perfCounterCount;
    const VkGpaPerfCounterAMD* pPerfCounters;
    uint32_t streamingPerfTraceSampleInterval;
    VkDeviceSize perfCounterDeviceMemoryLimit;
    VkBool32 sqThreadTraceEnable;
    VkBool32 sqThreadTraceSuppressInstructionTokens;
    VkDeviceSize sqThreadTraceDeviceMemoryLimit;
    VkPipelineStageFlags timingPreSample;
    VkPipelineStageFlags timingPostSample;
} VkGpaSampleBeginInfoAMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `sampleType` is a [VkGpaSampleTypeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) value specifying the type of sample.
- `sampleInternalOperations` is a boolean indicating whether internal driver operations are included in the results.
- `cacheFlushOnCounterCollection` is a boolean indicating whether the driver should insert cache flush and invalidate events before and after every sample.
- `sqShaderMaskEnable` is a boolean indicating whether `sqShaderMask` specifies the shader stages to sample. If [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), all shader stages are sampled.
- `sqShaderMask` is a bitmask of [VkGpaSqShaderStageFlagBitsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) values specifying which shader stages to sample. Shader stage bits that are not relevant to the specific device are ignored.
- `perfCounterCount` is the number of counters in the `pPerfCounters` array.
- `pPerfCounters` is a pointer to an array of [VkGpaPerfCounterAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfCounterAMD.html) structures specifying the counters to be sampled. If `sampleType` is [VK\_GPA\_SAMPLE\_TYPE\_CUMULATIVE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) `pPerfCounters` specifies the counters that are sampled at the beginning and at the end of the sample period. If `sampleType` is [VK\_GPA\_SAMPLE\_TYPE\_TRACE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) then the SPM data will be added to the samples RGP data blob.
- `streamingPerfTraceSampleInterval` is a value specifying the period for SPM samples in cycles, and is ignored if `sampleType` is not [VK\_GPA\_SAMPLE\_TYPE\_TRACE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html).
- `perfCounterDeviceMemoryLimit` is a value specifying the maximum amount of GPU memory that this sample can allocate for SPM data. If `sampleType` is not [VK\_GPA\_SAMPLE\_TYPE\_TRACE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) this value is ignored.
- `sqThreadTraceEnable` is a boolean specifying whether SQTT data should be included. If `sampleType` is not [VK\_GPA\_SAMPLE\_TYPE\_TRACE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) this value is ignored.
- `sqThreadTraceSuppressInstructionTokens` is a boolean specifying whether instruction-level SQTT tokens should be captured. If [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the amount of sample data is significantly reduced. If `sampleType` is not [VK\_GPA\_SAMPLE\_TYPE\_TRACE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) this value is ignored.
- `sqThreadTraceDeviceMemoryLimit` is a value specifying the maximum amount of GPU memory in bytes that this sample can allocate for the SQTT buffer. If `0`, the maximum size to prevent dropping tokens towards the end of the sample is allocated. If `sampleType` is not [VK\_GPA\_SAMPLE\_TYPE\_TRACE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) this value is ignored.
- `timingPreSample` is a [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html) mask of pipeline stages specifying where the begin timestamp should take place. If `sampleType` is not [VK\_GPA\_SAMPLE\_TYPE\_TIMING\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) this value is ignored.
- `timingPostSample` is a [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html) mask of pipeline stages specifying where the end timestamp should take place. If `sampleType` is not [VK\_GPA\_SAMPLE\_TYPE\_TIMING\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) this value is ignored.

### Valid Usage

- If `sampleType` is [VK\_GPA\_SAMPLE\_TYPE\_CUMULATIVE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html), the [`VkPhysicalDeviceGpaFeaturesAMD`::`perfCounters`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-perfCounters) feature **must** be enabled
- If `sampleType` is [VK\_GPA\_SAMPLE\_TYPE\_TRACE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html), at least one of the [`VkPhysicalDeviceGpaFeaturesAMD`::`streamingPerfCounters`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-streamingPerfCounters) or [`VkPhysicalDeviceGpaFeaturesAMD`::`sqThreadTracing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-sqThreadTracing) features **must** be enabled
- If `sqThreadTraceEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the [`VkPhysicalDeviceGpaFeaturesAMD`::`sqThreadTracing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-sqThreadTracing) feature **must** be enabled

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkGpaPerfCounterAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfCounterAMD.html), [VkGpaSampleTypeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html), [VkGpaSqShaderStageFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagsAMD.html), [VkPipelineStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBeginGpaSampleAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginGpaSampleAMD.html)
