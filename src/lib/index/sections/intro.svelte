<script>
	import Resume from '$lib/resume.svelte';
	import { Link } from '@gleich/ui';
</script>

<div class="container">
	<p>Hey, I'm Matt Gleich</p>
	<div>
		I'm a 5th year (5 year program due to
		<Link href="https://www.rit.edu/careerservices/students/co-op">RIT COOP</Link>
		program) computer science student at the
		<Link href="https://rit.edu">Rochester Institute of Technology (RIT)</Link>. This website serves
		as a portfolio showcasing my projects, work experience, and personal interests. I am passionate
		about applying my technical skills to develop practical solutions while continually expanding my
		expertise. If you'd like to discuss a project or explore potential opportunities, please contact
		me at
		<a href="mailto:email@mattglei.ch">email@mattglei.ch</a>. Additional details about my
		professional work are in my <Resume />.
	</div>
</div>

<style>
	.container {
		display: flex;
		flex-direction: column;
		gap: 5px;
		margin: 10px;
		margin-top: 0;
		margin-bottom: 60px;
	}

	@media (max-width: 500px) {
		.container {
			gap: 10px;
			margin-left: 0;
			margin-right: 0;
		}
	}

	@media (max-width: 400px) {
		.container {
			margin-bottom: 30px;
		}
	}
</style>
