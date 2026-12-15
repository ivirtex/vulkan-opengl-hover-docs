[**VkGpaSqShaderStageFlagBitsAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) — Bitmask specifying GPU shader stage to sample

Bits which **can** be set to control which GPU shader stages are sampled, are:

```c
// Provided by VK_AMD_gpa_interface
typedef enum VkGpaSqShaderStageFlagBitsAMD {
    VK_GPA_SQ_SHADER_STAGE_PS_BIT_AMD = 0x00000001,
    VK_GPA_SQ_SHADER_STAGE_VS_BIT_AMD = 0x00000002,
    VK_GPA_SQ_SHADER_STAGE_GS_BIT_AMD = 0x00000004,
    VK_GPA_SQ_SHADER_STAGE_ES_BIT_AMD = 0x00000008,
    VK_GPA_SQ_SHADER_STAGE_HS_BIT_AMD = 0x00000010,
    VK_GPA_SQ_SHADER_STAGE_LS_BIT_AMD = 0x00000020,
    VK_GPA_SQ_SHADER_STAGE_CS_BIT_AMD = 0x00000040,
} VkGpaSqShaderStageFlagBitsAMD;
```

## Description

- [VK\_GPA\_SQ\_SHADER\_STAGE\_PS\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) specifies the pixel shader stage.
- [VK\_GPA\_SQ\_SHADER\_STAGE\_VS\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) specifies the vertex shader stage.
- [VK\_GPA\_SQ\_SHADER\_STAGE\_GS\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) specifies the geometry shader stage.
- [VK\_GPA\_SQ\_SHADER\_STAGE\_ES\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) specifies the export shader stage.
- [VK\_GPA\_SQ\_SHADER\_STAGE\_HS\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) specifies the hull shader stage.
- [VK\_GPA\_SQ\_SHADER\_STAGE\_LS\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) specifies the local shader stage.
- [VK\_GPA\_SQ\_SHADER\_STAGE\_CS\_BIT\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html) specifies the compute shader stage.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkGpaSqShaderStageFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagsAMD.html)
