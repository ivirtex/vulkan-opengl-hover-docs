[**VkGpaSampleTypeAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) — Enum providing the sample type

Values which **can** be set in [VkGpaSampleBeginInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleBeginInfoAMD.html)::`sampleType` are:

```c
// Provided by VK_AMD_gpa_interface
typedef enum VkGpaSampleTypeAMD {
    VK_GPA_SAMPLE_TYPE_CUMULATIVE_AMD = 0,
    VK_GPA_SAMPLE_TYPE_TRACE_AMD = 1,
    VK_GPA_SAMPLE_TYPE_TIMING_AMD = 2,
} VkGpaSampleTypeAMD;
```

## Description

- [VK\_GPA\_SAMPLE\_TYPE\_CUMULATIVE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) specifies that one 64-bit result will be returned per global performance counter, representing the cumulative delta for that counter over the sample period. Cumulative samples **must** begin and end in the same command buffer.
- [VK\_GPA\_SAMPLE\_TYPE\_TRACE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) specifies that a buffer will be filled with SQTT results data in RGP file format, and/or streaming performance monitor data. Trace samples **may** span multiple command buffers.
- [VK\_GPA\_SAMPLE\_TYPE\_TIMING\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html) specifies that two 64-bit results will be recorded to gather timestamp data.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkGpaSampleBeginInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleBeginInfoAMD.html)
