[**VkSubgroupFeatureFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) — Bitmask describing what group operations are supported with subgroup scope

Bits which **can** be set in [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`supportedOperations` and [VkPhysicalDeviceVulkan11Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Properties.html)::`subgroupSupportedOperations` to specify supported [group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-group-operations) with [subgroup scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup) are:

```c
// Provided by VK_VERSION_1_1
typedef enum VkSubgroupFeatureFlagBits {
    VK_SUBGROUP_FEATURE_BASIC_BIT = 0x00000001,
    VK_SUBGROUP_FEATURE_VOTE_BIT = 0x00000002,
    VK_SUBGROUP_FEATURE_ARITHMETIC_BIT = 0x00000004,
    VK_SUBGROUP_FEATURE_BALLOT_BIT = 0x00000008,
    VK_SUBGROUP_FEATURE_SHUFFLE_BIT = 0x00000010,
    VK_SUBGROUP_FEATURE_SHUFFLE_RELATIVE_BIT = 0x00000020,
    VK_SUBGROUP_FEATURE_CLUSTERED_BIT = 0x00000040,
    VK_SUBGROUP_FEATURE_QUAD_BIT = 0x00000080,
  // Provided by VK_VERSION_1_4
    VK_SUBGROUP_FEATURE_ROTATE_BIT = 0x00000200,
  // Provided by VK_VERSION_1_4
    VK_SUBGROUP_FEATURE_ROTATE_CLUSTERED_BIT = 0x00000400,
  // Provided by VK_EXT_shader_subgroup_partitioned
    VK_SUBGROUP_FEATURE_PARTITIONED_BIT_EXT = 0x00000100,
  // Provided by VK_NV_shader_subgroup_partitioned
    VK_SUBGROUP_FEATURE_PARTITIONED_BIT_NV = VK_SUBGROUP_FEATURE_PARTITIONED_BIT_EXT,
  // Provided by VK_KHR_shader_subgroup_rotate
    VK_SUBGROUP_FEATURE_ROTATE_BIT_KHR = VK_SUBGROUP_FEATURE_ROTATE_BIT,
  // Provided by VK_KHR_shader_subgroup_rotate
    VK_SUBGROUP_FEATURE_ROTATE_CLUSTERED_BIT_KHR = VK_SUBGROUP_FEATURE_ROTATE_CLUSTERED_BIT,
} VkSubgroupFeatureFlagBits;
```

## Description

- [VK\_SUBGROUP\_FEATURE\_BASIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniform` capability.
- [VK\_SUBGROUP\_FEATURE\_VOTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformVote` capability.
- [VK\_SUBGROUP\_FEATURE\_ARITHMETIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformArithmetic` capability.
- [VK\_SUBGROUP\_FEATURE\_BALLOT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformBallot` capability.
- [VK\_SUBGROUP\_FEATURE\_SHUFFLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformShuffle` capability.
- [VK\_SUBGROUP\_FEATURE\_SHUFFLE\_RELATIVE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformShuffleRelative` capability.
- [VK\_SUBGROUP\_FEATURE\_CLUSTERED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformClustered` capability.
- [VK\_SUBGROUP\_FEATURE\_QUAD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformQuad` capability.
- [VK\_SUBGROUP\_FEATURE\_PARTITIONED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformPartitionedEXT` capability.
- [VK\_SUBGROUP\_FEATURE\_ROTATE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules containing the `GroupNonUniformRotateKHR` capability.
- [VK\_SUBGROUP\_FEATURE\_ROTATE\_CLUSTERED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifies the device will accept SPIR-V shader modules that use the `ClusterSize` operand to `OpGroupNonUniformRotateKHR`.

## See Also

[VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkSubgroupFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlags.html)
