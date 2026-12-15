[**VK_EXT_shader_early_and_late_fragment_tests**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_early_and_late_fragment_tests.html) — device extension

## Description

This extension adds the `EarlyAndLateFragmentTestsEXT` SPIR-V execution mode.

If a fragment shader writes to storage resources, the depth and stencil tests normally run after the shader, so those writes always happen. This execution mode lets the shader also allow the depth and stencil tests to run before it, so occluded fragments can be discarded without being shaded.

If a fragment is discarded by these early tests, the shader does not run for it and its storage writes do not happen. Applications **must** not rely on those writes for fragments that are discarded this way.

This is a multi-vendor version of `VK_AMD_shader_early_and_late_fragment_tests`, and adds only the `EarlyAndLateFragmentTestsEXT` execution mode.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderEarlyAndLateFragmentTestsFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderEarlyAndLateFragmentTestsFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_SHADER_EARLY_AND_LATE_FRAGMENT_TESTS_EXTENSION_NAME`
- `VK_EXT_SHADER_EARLY_AND_LATE_FRAGMENT_TESTS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_EARLY\_AND\_LATE\_FRAGMENT\_TESTS\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
