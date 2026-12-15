[**VkShaderResourceUsageAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderResourceUsageAMD.html) — Resource usage information about a particular shader within a pipeline

The `VkShaderResourceUsageAMD` structure is defined as:

```c
// Provided by VK_AMD_shader_info
typedef struct VkShaderResourceUsageAMD {
    uint32_t numUsedVgprs;
    uint32_t numUsedSgprs;
    uint32_t ldsSizePerLocalWorkGroup;
    size_t ldsUsageSizeInBytes;
    size_t scratchMemUsageInBytes;
} VkShaderResourceUsageAMD;
```

## Members

- `numUsedVgprs` is the number of vector instruction general-purpose registers used by this shader.
- `numUsedSgprs` is the number of scalar instruction general-purpose registers used by this shader.
- `ldsSizePerLocalWorkGroup` is the maximum local data store size per work group in bytes.
- `ldsUsageSizeInBytes` is the LDS usage size in bytes per work group by this shader.
- `scratchMemUsageInBytes` is the scratch memory usage in bytes by this shader.

## See Also

[VK\_AMD\_shader\_info](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_shader_info.html), [VkShaderStatisticsInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStatisticsInfoAMD.html)
