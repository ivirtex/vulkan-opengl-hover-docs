[**VK_SEC_amigo_profiling**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SEC_amigo_profiling.html) — device extension

## Description

This extension is intended to communicate information from layered API implementations such as ANGLE to internal proprietary system schedulers. It has no behavioral implications beyond enabling more intelligent behavior from the system scheduler.

Application developers should avoid using this extension. It is documented solely for the benefit of tools and layer developers, who may need to manipulate `pNext` chains that include these structures.

> There is currently no specification language written for this extension. The links to APIs defined by the extension are to stubs that only include generated content such as API declarations and implicit valid usage statements.

> This extension is only intended for use in specific embedded environments with known implementation details, and is therefore undocumented.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceAmigoProfilingFeaturesSEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceAmigoProfilingFeaturesSEC.html)
- Extending [VkSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html):

  - [VkAmigoProfilingSubmitInfoSEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkAmigoProfilingSubmitInfoSEC.html)

## New Enum Constants

- `VK_SEC_AMIGO_PROFILING_EXTENSION_NAME`
- `VK_SEC_AMIGO_PROFILING_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_AMIGO\_PROFILING\_SUBMIT\_INFO\_SEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_AMIGO\_PROFILING\_FEATURES\_SEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
